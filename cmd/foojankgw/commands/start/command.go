package start

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"

	"github.com/urfave/cli/v3"
	_ "modernc.org/sqlite"

	"github.com/foohq/foojank"
	"github.com/foohq/foojank/cmd/foojankgw/actions"
	"github.com/foohq/foojank/cmd/foojankgw/flags"
	"github.com/foohq/foojank/internal/config"
	"github.com/foohq/foojank/internal/gateway"
	"github.com/foohq/foojank/internal/gateway/consumer"
	"github.com/foohq/foojank/internal/gateway/handler"
	"github.com/foohq/foojank/internal/gateway/publisher"
	"github.com/foohq/foojank/internal/sqlkv"
	"github.com/foohq/foojank/internal/sqlqueue"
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
				Sources: flags.Env(flags.AdaptersDir),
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

func action(ctx context.Context, c *cli.Command) error {
	conf := actions.GetConfigFromContext(ctx)
	logger := actions.GetLoggerFromContext(ctx)
	srv := actions.GetServerFromContext(ctx)

	databaseDir, _ := conf.String(flags.DatabaseDir)

	err := os.MkdirAll(databaseDir, 0o700)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot create database directory: %v", err)
		return err
	}

	db, err := sql.Open("sqlite", filepath.Join(databaseDir, "gateway.db"))
	if err != nil {
		logger.ErrorContext(ctx, "Cannot open database: %v", err)
		return err
	}
	defer db.Close()

	agentInbox, err := sqlqueue.Open(ctx, db, "agent-inbox")
	if err != nil {
		logger.ErrorContext(ctx, "Cannot open queue %q: %v", "agent-inbox", err)
		return err
	}

	registrations, err := sqlqueue.Open(ctx, db, "agent-registrations")
	if err != nil {
		logger.ErrorContext(ctx, "Cannot open queue %q: %v", "agent-registrations", err)
		return err
	}

	adapters, err := sqlkv.Open(ctx, db, "adapters")
	if err != nil {
		logger.ErrorContext(ctx, "Cannot open store %q: %v", "adapters", err)
		return err
	}

	agents, err := sqlkv.Open(ctx, db, "agents")
	if err != nil {
		logger.ErrorContext(ctx, "Cannot open store %q: %v", "agents", err)
		return err
	}

	/*var plugins []*supervisor.PluginContext
	// TODO: remove hardcoded slice
	for _, name := range []string{"foojank-http-adapter"} {
		plug := supervisor.Run(ctx, supervisor.Plugin{
			Name: name,
			Config: plugin.ClientConfig{
				HandshakeConfig: adapter.HandshakeConfig,
				Plugins:         plugin.PluginSet{},
				Cmd:             exec.Command(filepath.Join(adaptersDir, name)),
				SyncStdout:      os.Stdout,
				SyncStderr:      os.Stderr,
				Logger:          nil, // TODO
			},
			Started: func(ctx context.Context, v any) error {
				a, ok := v.(adapter.Adapter)
				if !ok {
					return errors.New("invalid value: requires adapter")
				}

				err := a.Setup()
				if err != nil {
					return err
				}

				err = a.AttachHost(struct{}{
					// TODO
					queue: agentInbox,
				})
				if err != nil {
					return err
				}

				return nil
			},
			Stopped: func(ctx context.Context, v any, err error) error {
				if err != nil {
					return err
				}

				a, ok := v.(adapter.Adapter)
				if !ok {
					return errors.New("invalid value: requires adapter")
				}

				err = a.Shutdown()
				if err != nil {
					return err
				}

				return nil
			},
			Events:       nil,             // TODO
			RestartDelay: 5 * time.Second, // TODO: configurable
		})
		plugins = append(plugins, plug)
	}
	defer func() {
		for i := range plugins {
			_ = plugins[i].Close()
		}
	}()*/

	gatewayID := srv.UserID()

	err = gateway.New(logger, gateway.Config{
		Consumer: consumer.New(logger, consumer.Config{
			Connection: srv.Conn(),
			GatewayID:  gatewayID,
		}),
		Handler: handler.New(logger, handler.Config{
			DB:               db,
			Messages:         agentInbox,
			Registrations:    registrations,
			AllRegistrations: agents,
			Adapters:         adapters,
		}),
		Publisher: publisher.New(logger, publisher.Config{
			Connection: srv.Conn(),
		}),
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
