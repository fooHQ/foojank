package supervisor

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"sync"
	"time"

	"github.com/hashicorp/go-plugin"
)

// TODO: consider moving Name, Started, Stopped, Event in PluginContext configuration
type Plugin struct {
	Name         string
	Config       plugin.ClientConfig
	Started      func(context.Context, any) error
	Stopped      func(context.Context, any, error) error
	Events       map[int]func(context.Context, any, any) error
	RestartDelay time.Duration
}

type Event struct {
	Code int
	Data any
}

type PluginContext struct {
	doneCh  chan struct{}
	eventCh chan Event
	err     error
	mx      sync.RWMutex
	cancel  context.CancelFunc
}

func Run(p Plugin) *PluginContext {
	ctx, cancel := context.WithCancel(context.Background())
	s := &PluginContext{
		doneCh:  make(chan struct{}),
		eventCh: make(chan Event, 5),
		cancel:  cancel,
	}
	go func() {
		err := s.supervise(ctx, p)
		s.mx.Lock()
		s.err = err
		s.mx.Unlock()
		close(s.doneCh)
	}()
	return s
}

func (s *PluginContext) Emit(ctx context.Context, event Event) error {
	select {
	case s.eventCh <- event:
		return nil
	case <-s.doneCh:
		return errors.New("supervisor is not running")
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *PluginContext) Close() error {
	s.cancel()
	<-s.doneCh
	return nil
}

// Done is closed when the supervisor loop has returned.
func (s *PluginContext) Done() <-chan struct{} {
	return s.doneCh
}

func (s *PluginContext) Error() error {
	s.mx.RLock()
	err := s.err
	s.mx.RUnlock()
	return err
}

func (s *PluginContext) supervise(ctx context.Context, p Plugin) error {
	delay := p.RestartDelay
	if delay <= 0 {
		delay = 1 * time.Second
	}

	for {
		err := s.run(ctx, p)
		if err != nil {
			return err
		}

		select {
		case <-time.After(delay):
			continue
		case <-ctx.Done():
			return nil
		}
	}
}

func (s *PluginContext) run(ctx context.Context, p Plugin) error {
	clientConf := p.Config
	clientConf.Cmd = cloneCmd(clientConf.Cmd)

	c := plugin.NewClient(&clientConf)
	defer c.Kill()

	proto, err := c.Client()
	if err != nil {
		return err
	}

	dispensed, err := proto.Dispense(p.Name)
	if err != nil {
		return err
	}

	if p.Started != nil {
		err = p.Started(ctx, dispensed)
		if err != nil {
			return err
		}
	}

	// Observe if client hasn't exited.
loop:
	for {
		if c.Exited() {
			err = errors.New("plugin exited")
			break
		}

		select {
		case event := <-s.eventCh:
			if p.Events[event.Code] != nil {
				err := p.Events[event.Code](ctx, dispensed, event.Data)
				if err != nil {
					return err
				}
			}
			continue

		case <-time.After(500 * time.Millisecond):
			continue

		case <-ctx.Done():
			break loop
		}
	}

	if p.Stopped != nil {
		err = p.Stopped(ctx, dispensed, err)
		if err != nil {
			return err
		}
	}

	return nil
}

func cloneCmd(in *exec.Cmd) *exec.Cmd {
	if in == nil {
		return nil
	}
	out := &exec.Cmd{
		Path:        in.Path,
		Args:        slices.Clone(in.Args),
		Env:         slices.Clone(in.Env),
		Dir:         in.Dir,
		Stdin:       in.Stdin,
		Stdout:      in.Stdout,
		Stderr:      in.Stderr,
		ExtraFiles:  slices.Clone(in.ExtraFiles),
		SysProcAttr: in.SysProcAttr,
		Cancel:      in.Cancel,
		WaitDelay:   in.WaitDelay,
	}
	return out
}
