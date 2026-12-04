package start

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/nutsdb/nutsdb"
	"github.com/urfave/cli/v3"

	"github.com/foohq/foojank"
	"github.com/foohq/foojank/clients/gateway"
	"github.com/foohq/foojank/internal/foojankgw"
	"github.com/foohq/foojank/internal/foojankgw/launcher"
	"github.com/foohq/foojank/internal/queue"

	"github.com/foohq/foojank/cmd/foojankgw/flags"

	"github.com/foohq/foojank/cmd/foojankgw/actions"

	"github.com/foohq/foojank/internal/config"

	"github.com/foohq/foojank/internal/foojankgw/consumer"
	"github.com/foohq/foojank/internal/foojankgw/handler"
	"github.com/foohq/foojank/internal/foojankgw/publisher"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:    "start",
		Usage:   "Start gateway",
		Version: foojank.Version(),
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    flags.ServerURL,
				Usage:   "set server URL",
				Sources: flags.Env(flags.ServerURL),
			},
			&cli.StringFlag{
				Name:      flags.ServerCertificate,
				Usage:     "set path to server's certificate",
				TakesFile: true,
				Sources:   flags.Env(flags.ServerCertificate),
			},
			&cli.StringFlag{
				Name:    flags.Credential,
				Usage:   "set credential",
				Sources: flags.Env(flags.Credential),
			},
			&cli.StringFlag{
				Name:    flags.DatabaseDir,
				Usage:   "set path to a database directory",
				Sources: flags.Env(flags.DatabaseDir),
			},
			&cli.StringFlag{
				Name:    flags.AdaptersDir,
				Usage:   "set path to a directory with adapters",
				Sources: flags.Env(flags.DatabaseDir),
			},
			&cli.BoolFlag{
				Name:    flags.NoColor,
				Usage:   "disable color output",
				Sources: flags.Env(flags.NoColor),
			},
		},
		Before: before,
		Action: action,
		// TODO: shell completion
		CommandNotFound:       actions.CommandNotFound,
		OnUsageError:          actions.UsageError,
		HideHelpCommand:       true,
		EnableShellCompletion: true,
	}
}

func before(ctx context.Context, c *cli.Command) (context.Context, error) {
	ctx, err := actions.LoadConfig(os.Stderr, validateConfiguration)(ctx, c)
	if err != nil {
		return ctx, err
	}

	ctx, err = actions.SetupLogger(os.Stderr)(ctx, c)
	if err != nil {
		return ctx, err
	}

	ctx, err = actions.SetupServer(os.Stderr)(ctx, c)
	if err != nil {
		return ctx, err
	}

	return ctx, nil
}

type adapter struct {
	path         string
	args         []string
	restartDelay time.Duration
}

func (a *adapter) Path() string {
	return a.path
}

func (a *adapter) Args() []string {
	return a.args
}

func (a *adapter) RestartDelay() time.Duration {
	return a.restartDelay
}

func action(ctx context.Context, c *cli.Command) error {
	conf := actions.GetConfigFromContext(ctx)
	logger := actions.GetLoggerFromContext(ctx)
	srv := actions.GetServerFromContext(ctx)

	databaseDir, _ := conf.String(flags.DatabaseDir)
	adaptersDir, _ := conf.String(flags.AdaptersDir)

	db, err := nutsdb.Open(
		nutsdb.DefaultOptions,
		nutsdb.WithDir(databaseDir),
	)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot open database: %v", err)
		return err
	}

	agentInbox := queue.New(db, "agent-inbox")
	err = agentInbox.Open()
	if err != nil {
		logger.ErrorContext(ctx, "Cannot open queue %q: %v", "agent-inbox", err)
		return err
	}

	var adapters []foojankgw.Adapter
	// TODO: remove hardcoded slice
	for _, name := range []string{"foojank-http-adapter"} {
		// TODO: configure adapter!
		adapters = append(adapters, &adapter{
			path:         filepath.Join(adaptersDir, name),
			args:         []string{},
			restartDelay: 4 * time.Second,
		})
	}

	gatewayID := srv.UserID()

	err = foojankgw.New(logger, foojankgw.Config{
		Consumer: consumer.New(logger, consumer.Config{
			Connection: srv.Conn(),
			GatewayID:  gatewayID,
		}),
		Handler: handler.New(logger, handler.Config{
			Gateway:    gateway.New(srv),
			AgentInbox: agentInbox,
		}),
		Publisher: publisher.New(logger, publisher.Config{
			Connection: srv.Conn(),
		}),
		Launcher: launcher.New(logger, launcher.Config{
			AgentInbox: agentInbox,
		}),
		Adapters: adapters,
	}).Start(ctx)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot start daemon: %v", err)
		return err
	}

	return nil
}

func validateConfiguration(conf *config.Config) error {
	for _, opt := range []string{
		flags.ServerURL,
		flags.Credential,
		flags.DatabaseDir,
		flags.AdaptersDir,
	} {
		switch opt {
		case flags.ServerURL:
			v, ok := conf.String(opt)
			if !ok || v == "" {
				return errors.New("server URL not configured")
			}
		case flags.Credential:
			v, ok := conf.String(opt)
			if !ok || v == "" {
				return errors.New("credential not configured")
			}
		case flags.DatabaseDir:
			v, ok := conf.String(opt)
			if !ok || v == "" {
				return errors.New("database directory not configured")
			}
		case flags.AdaptersDir:
			v, ok := conf.String(opt)
			if !ok || v == "" {
				return errors.New("adapters directory not configured")
			}
		}
	}
	return nil
}
