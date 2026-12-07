package supervisor

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"time"

	"github.com/hashicorp/go-plugin"

	"github.com/foohq/foojank/adapter"
)

type Plugin struct {
	Name         string
	Args         []string
	Config       plugin.ClientConfig
	Started      func(any) error
	Stopped      func(any, error) error
	Events       map[int]func(any, any) error
	RestartDelay time.Duration
}

type Supervisor struct{}

func (s *Supervisor) Emit(event int, data any) error {
	// TODO: must pass event and execute the event handle
	return nil
}

func (s *Supervisor) Close() error {
	// TODO: must terminate all running plugins
	return nil
}

func Run(ctx context.Context, p Plugin) (*Supervisor, error) {
	delay := p.RestartDelay
	if delay <= 0 {
		delay = 1 * time.Second
	}

	for {
		err := supervise(ctx, p)
		if err != nil {
			return nil, err
		}

		select {
		case <-time.After(delay):
			continue
		case <-ctx.Done():
			return nil, nil
		}
	}
}

func supervise(ctx context.Context, p Plugin) error {
	clientConf := p.Config
	clientConf.Cmd = cloneCmd(clientConf.Cmd)

	c := plugin.NewClient(&clientConf)
	defer c.Kill()

	proto, err := c.Client()
	if err != nil {
		return err
	}

	raw, err := proto.Dispense(adapter.PluginName)
	if err != nil {
		return err
	}

	dispensed, ok := raw.(adapter.Adapter)
	if !ok {
		return errors.New("invalid value dispensed")
	}

	err = p.Started(dispensed)
	if err != nil {
		return err
	}

	// Observe if client hasn't exited.
loop:
	for {
		if c.Exited() {
			err = errors.New("plugin exited")
			break
		}
		select {
		case <-time.After(500 * time.Millisecond):
			continue
			// TODO: handle emitted events!
		case <-ctx.Done():
			break loop
		}
	}

	err = p.Stopped(dispensed, err)
	if err != nil {
		return err
	}

	return nil
}

func cloneCmd(in *exec.Cmd) *exec.Cmd {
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
