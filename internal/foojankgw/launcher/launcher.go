package launcher

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"time"

	"github.com/hashicorp/go-plugin"

	"github.com/foohq/foojank/adapter"
	"github.com/foohq/foojank/internal/foojankgw"
	"github.com/foohq/foojank/internal/log"
)

type Config struct {
	Gateway adapter.Gateway
}

type Launcher struct {
	conf   Config
	logger *log.Logger
}

func New(logger *log.Logger, conf Config) *Launcher {
	return &Launcher{
		logger: logger,
		conf:   conf,
	}
}

func (l *Launcher) Launch(ctx context.Context, a foojankgw.Adapter) error {
	delay := a.RestartDelay()
	if delay <= 0 {
		delay = 1 * time.Second
	}

	for {
		err := l.supervise(ctx, a.Name(), a.Path(), a.Args())
		if err != nil {
			return err
		}

		select {
		case <-time.After(delay):
			continue
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (l *Launcher) supervise(ctx context.Context, name, path string, args []string) error {
	c := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig: adapter.HandshakeConfig,
		Plugins: plugin.PluginSet{
			name: &adapter.Plugin{},
		},
		Cmd:        exec.Command(path, args...),
		SyncStdout: os.Stdout,
		SyncStderr: os.Stderr,
	})
	defer c.Kill()

	proto, err := c.Client()
	if err != nil {
		return err
	}

	dispensed, err := proto.Dispense(name)
	if err != nil {
		return err
	}

	err = l.started(dispensed)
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
		case <-ctx.Done():
			break loop
		}
	}

	err = l.stopped(dispensed, err)
	if err != nil {
		return err
	}

	return nil
}

func (l *Launcher) started(dispensed any) error {
	p, ok := dispensed.(adapter.Adapter)
	if !ok {
		return errors.New("invalid value dispensed")
	}

	err := p.Setup()
	if err != nil {
		return err
	}

	err = p.AttachGateway(l.conf.Gateway)
	if err != nil {
		return err
	}

	return nil
}

func (l *Launcher) stopped(dispensed any, err error) error {
	p, ok := dispensed.(adapter.Adapter)
	if !ok {
		return errors.New("invalid value dispensed")
	}

	if err != nil {
		return nil
	}

	err = p.Shutdown()
	if err != nil {
		return err
	}

	return nil
}
