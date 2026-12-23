package launcher

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/hashicorp/go-plugin"

	"github.com/foohq/foojank/adapter"
	"github.com/foohq/foojank/internal/log"
	"github.com/foohq/foojank/internal/sqlkv"
	"github.com/foohq/foojank/internal/sqlqueue"
	"github.com/foohq/foojank/internal/supervisor"
	protogw "github.com/foohq/foojank/proto/gateway"
)

const (
	defaultInterval = 5 * time.Second
	restartDelay    = 5 * time.Second
)

// CommandKey is the adapter config entry that names the executable inside
// AdaptersDir. The value is a single path element, for example
// "foojank-http-adapter".
const CommandKey = "command"

// ErrCommandNotConfigured is returned when an adapter row has no executable name.
var ErrCommandNotConfigured = errors.New("adapter command is not configured")

// Process is one supervised adapter process.
type Process interface {
	Done() <-chan struct{}
	Close() error
}

type Config struct {
	DB            *sql.DB
	AgentInbox    *sqlqueue.Queue
	Registrations *sqlqueue.Queue
	Adapters      *sqlkv.Store
	AdaptersDir   string
	// Wake is a buffer-1 doorbell. A receive means the adapters table may
	// have changed. The launcher still lists the table to see what changed.
	Wake <-chan struct{}
	// Interval is how often the launcher lists the table when Wake is quiet.
	// Zero uses a 5 second default.
	Interval time.Duration
	// Start overrides process creation. Tests set it. Production leaves it nil.
	Start func(context.Context, string, []byte) (Process, error)
}

// Doorbell wakes a launcher without naming an adapter. Notify never blocks.
type Doorbell struct {
	ch chan struct{}
}

func NewDoorbell() *Doorbell {
	return &Doorbell{ch: make(chan struct{}, 1)}
}

func (d *Doorbell) Notify() {
	if d == nil {
		return
	}
	select {
	case d.ch <- struct{}{}:
	default:
	}
}

func (d *Doorbell) C() <-chan struct{} {
	if d == nil {
		return nil
	}
	return d.ch
}

type Launcher struct {
	conf    Config
	logger  *log.Logger
	running map[string]*runningProc
	skipped map[string][]byte
}

type runningProc struct {
	proc    Process
	payload []byte
}

func New(logger *log.Logger, conf Config) *Launcher {
	return &Launcher{
		conf:    conf,
		logger:  logger,
		running: make(map[string]*runningProc),
		skipped: make(map[string][]byte),
	}
}

// Run lists the adapters table and converges supervised processes to that set.
// It returns when ctx is cancelled. A plugin exit is restarted on a later pass
// and is not returned.
func (l *Launcher) Run(ctx context.Context) error {
	defer l.stopAll()

	interval := l.conf.Interval
	if interval <= 0 {
		interval = defaultInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	l.reconcile(ctx)
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-l.conf.Wake:
			l.reconcile(ctx)
		case <-ticker.C:
			l.reconcile(ctx)
		}
	}
}

func (l *Launcher) reconcile(ctx context.Context) {
	if l.conf.Adapters == nil || l.conf.DB == nil {
		return
	}

	records, err := l.conf.Adapters.List(ctx, l.conf.DB)
	if err != nil {
		l.warn(ctx, "Cannot list adapters: %v", err)
		return
	}

	desired := make(map[string][]byte, len(records))
	for _, rec := range records {
		desired[rec.ID] = rec.Payload
	}

	for id, proc := range l.running {
		payload, ok := desired[id]
		if ok && bytes.Equal(proc.payload, payload) && !exited(proc.proc) {
			continue
		}
		err := proc.proc.Close()
		if err != nil {
			l.warn(ctx, "Cannot stop adapter %q: %v", id, err)
		}
		if !ok {
			l.info(ctx, "Adapter %q stopped", id)
		}
		delete(l.running, id)
	}

	for id := range l.skipped {
		if _, ok := desired[id]; !ok {
			delete(l.skipped, id)
		}
	}

	if ctx.Err() != nil {
		return
	}

	for id, payload := range desired {
		if _, ok := l.running[id]; ok {
			continue
		}
		if bytes.Equal(l.skipped[id], payload) {
			continue
		}

		proc, err := l.spawn(ctx, id, payload)
		if err != nil {
			l.skipped[id] = bytes.Clone(payload)
			l.warn(ctx, "Cannot start adapter %q: %v", id, err)
			continue
		}
		delete(l.skipped, id)
		l.running[id] = &runningProc{
			proc:    proc,
			payload: bytes.Clone(payload),
		}
	}
}

func (l *Launcher) spawn(ctx context.Context, id string, payload []byte) (Process, error) {
	if l.conf.Start != nil {
		return l.conf.Start(ctx, id, payload)
	}
	return l.supervise(ctx, id, payload)
}

func (l *Launcher) supervise(ctx context.Context, id string, payload []byte) (Process, error) {
	path, args, err := command(l.conf.AdaptersDir, payload)
	if err != nil {
		return nil, err
	}

	proc := supervisor.Run(ctx, supervisor.Plugin{
		Name: adapter.PluginName,
		Config: plugin.ClientConfig{
			HandshakeConfig: adapter.HandshakeConfig,
			Plugins: plugin.PluginSet{
				adapter.PluginName: &adapter.Plugin{},
			},
			Cmd:        exec.Command(path, args...),
			SyncStdout: os.Stdout,
			SyncStderr: os.Stderr,
		},
		Started: func(ctx context.Context, v any) error {
			a, ok := v.(adapter.Adapter)
			if !ok {
				return errors.New("invalid value dispensed")
			}

			err := a.Setup()
			if err != nil {
				return err
			}

			err = a.AttachHost(host{
				db:            l.conf.DB,
				queue:         l.conf.AgentInbox,
				registrations: l.conf.Registrations,
				adapterID:     id,
			})
			if err != nil {
				return err
			}
			l.info(ctx, "Adapter %q started", id)
			return nil
		},
		Stopped: func(ctx context.Context, v any, err error) error {
			if err != nil {
				l.warn(ctx, "Adapter %q exited: %v", id, err)
				return nil
			}

			a, ok := v.(adapter.Adapter)
			if !ok {
				return errors.New("invalid value dispensed")
			}
			return a.Shutdown()
		},
		RestartDelay: restartDelay,
	})
	return proc, nil
}

func (l *Launcher) stopAll() {
	for id, proc := range l.running {
		err := proc.proc.Close()
		if err != nil {
			l.warn(context.Background(), "Cannot stop adapter %q: %v", id, err)
		}
		delete(l.running, id)
	}
}

func (l *Launcher) warn(ctx context.Context, format string, args ...any) {
	if l.logger == nil {
		return
	}
	l.logger.WarnContext(ctx, format, args...)
}

func (l *Launcher) info(ctx context.Context, format string, args ...any) {
	if l.logger == nil {
		return
	}
	l.logger.InfoContext(ctx, format, args...)
}

func command(dir string, payload []byte) (string, []string, error) {
	if len(payload) == 0 {
		return "", nil, ErrCommandNotConfigured
	}

	v, err := protogw.Unmarshal(payload)
	if err != nil {
		return "", nil, err
	}
	req, ok := v.(protogw.RegisterAdapterRequest)
	if !ok {
		return "", nil, errors.New("invalid adapter record")
	}

	name, _ := req.Config[CommandKey].(string)
	if name == "" || name != filepath.Base(name) {
		return "", nil, ErrCommandNotConfigured
	}
	if dir == "" {
		return "", nil, ErrCommandNotConfigured
	}
	return filepath.Join(dir, name), nil, nil
}

func exited(proc Process) bool {
	select {
	case <-proc.Done():
		return true
	default:
		return false
	}
}

type host struct {
	db            *sql.DB
	queue         *sqlqueue.Queue
	registrations *sqlqueue.Queue
	adapterID     string
}

func (g host) GetMessages(agentID string, n int) ([][]byte, error) {
	return g.queue.Peek(context.Background(), g.db, agentID, n)
}

func (g host) AckMessages(agentID string, n int) error {
	return g.queue.Discard(context.Background(), g.db, agentID, n)
}

func (g host) GetRegistrations(n int) ([][]byte, error) {
	return g.registrations.Peek(context.Background(), g.db, g.adapterID, n)
}

func (g host) AckRegistrations(n int) error {
	return g.registrations.Discard(context.Background(), g.db, g.adapterID, n)
}
