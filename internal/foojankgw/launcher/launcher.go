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
	"github.com/foohq/foojank/internal/queue"
)

type Config struct {
	AgentInbox *queue.Queue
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
		err := l.supervise(ctx, a.Path(), a.Args())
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

func (l *Launcher) supervise(ctx context.Context, path string, args []string) error {
	c := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig: adapter.HandshakeConfig,
		Plugins: plugin.PluginSet{
			adapter.PluginName: &adapter.Plugin{},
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

	raw, err := proto.Dispense(adapter.PluginName)
	if err != nil {
		return err
	}

	dispensed, ok := raw.(adapter.Adapter)
	if !ok {
		return errors.New("invalid value dispensed")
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

func (l *Launcher) started(a adapter.Adapter) error {
	err := a.Setup()
	if err != nil {
		return err
	}

	err = a.AttachGateway(gateway{
		queue: l.conf.AgentInbox,
	})
	if err != nil {
		return err
	}

	return nil
}

func (l *Launcher) stopped(a adapter.Adapter, err error) error {
	if err != nil {
		return err
	}

	err = a.Shutdown()
	if err != nil {
		return err
	}

	return nil
}

type gateway struct {
	queue *queue.Queue
}

func (g gateway) GetMessages(agentID string, n int) ([][]byte, error) {
	println("GET MESSAGES!")
	defer println("GET MESSAGES DONE!")
	return g.queue.Peek([]byte(agentID), n)
}

func (g gateway) AckMessages(agentID string, n int) error {
	println("ACK MESSAGES!")
	defer println("ACK MESSAGES DONE!")
	return g.queue.Discard([]byte(agentID), n)
}
