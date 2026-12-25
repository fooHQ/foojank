package launcher

import (
	"context"
	"database/sql"
	"os"
	"os/exec"
	"time"

	"github.com/hashicorp/go-plugin"

	"github.com/foohq/foojank/adapter"
	"github.com/foohq/foojank/internal/log"
	"github.com/foohq/foojank/internal/sqlkv"
	"github.com/foohq/foojank/internal/sqlqueue"
	"github.com/foohq/foojank/internal/supervisor"
	protogw "github.com/foohq/foojank/proto/gateway"
)

type Config struct {
	DB            *sql.DB
	AgentInbox    *sqlqueue.Queue
	Registrations *sqlqueue.Queue
	Adapters      *sqlkv.Store
	WakeUpCh      <-chan struct{}
}

type Service struct {
	conf   Config
	logger *log.Logger
}

func New(logger *log.Logger, conf Config) *Service {
	return &Service{
		conf:   conf,
		logger: logger,
	}
}

func (s *Service) Start(ctx context.Context) error {
	s.logger.InfoContext(ctx, "Service %q started", "launcher")
	defer s.logger.InfoContext(ctx, "Service %q stopped", "launcher")

	for {
		select {
		case <-s.conf.WakeUpCh:
			s.reconcile(ctx)
		case <-ctx.Done():
			return nil
		}
	}
}

func (s *Service) reconcile(ctx context.Context) {
	records, err := s.conf.Adapters.List(ctx, s.conf.DB)
	if err != nil {
		s.logger.WarnContext(ctx, "Cannot list adapters: %v", err)
		return
	}

	for _, record := range records {
		v, err := protogw.Unmarshal(record.Payload)
		if err != nil {
			s.logger.WarnContext(ctx, "Cannot unmarshal adapter: %v", err)
			continue
		}

		a, ok := v.(*protogw.RegisterAdapterRequest)
		if !ok {
			s.logger.WarnContext(ctx, "Registered adapter is not of known type")
			continue
		}

		p := supervisor.Run(supervisor.Plugin{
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
				/*a, ok := v.(adapter.Adapter)
				if !ok {
					return errors.New("invalid value dispensed")
				}

				err := a.Setup()
				if err != nil {
					return err
				}

				err = a.AttachHost(host{
					db:            s.conf.DB,
					queue:         s.conf.AgentInbox,
					registrations: s.conf.Registrations,
					adapterID:     a.ID,
				})
				if err != nil {
					return err
				}

				s.logger.InfoContext(ctx, "Adapter %q started", id)
				return nil*/
				return nil
			},
			Stopped: func(ctx context.Context, v any, err error) error {
				/*if err != nil {
					l.warn(ctx, "Adapter %q exited: %v", id, err)
					return nil
				}

				a, ok := v.(adapter.Adapter)
				if !ok {
					return errors.New("invalid value dispensed")
				}
				return a.Shutdown()*/
				return nil
			},
			RestartDelay: 5 * time.Second,
		})
	}
}
