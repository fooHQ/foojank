package start

import (
	"context"
	"errors"
	"os"

	"github.com/urfave/cli/v3"

	"github.com/foohq/foojank"
	"github.com/foohq/foojank/clients/gateway"
	"github.com/foohq/foojank/cmd/foojankd/actions"
	"github.com/foohq/foojank/cmd/foojankd/flags"
	"github.com/foohq/foojank/internal/authdir"
	"github.com/foohq/foojank/internal/config"
	"github.com/foohq/foojank/internal/directory"
	"github.com/foohq/foojank/internal/foojankd"
	"github.com/foohq/foojank/internal/foojankd/consumer"
	"github.com/foohq/foojank/internal/foojankd/handler"
	"github.com/foohq/foojank/internal/foojankd/publisher"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:    "start",
		Usage:   "Start the daemon",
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
				Name:    flags.Account,
				Usage:   "set account name",
				Sources: flags.Env(flags.Account),
			},
			&cli.BoolFlag{
				Name:  flags.NoColor,
				Usage: "disable color output",
			},
		},
		Before:                before,
		Action:                action,
		ShellComplete:         actions.CompleteFlags,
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

	accountName, _ := conf.String(flags.Account)

	accountKey, err := authdir.GetAccountKey(accountName)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot read account key: %v", err)
		return err
	}

	agentDir, err := directory.OpenAgentDirectory(ctx, srv)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot open agent directory: %v", err)
		return err
	}

	gatewayDir, err := directory.OpenGatewayDirectory(ctx, srv)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot open gateway directory: %v", err)
		return err
	}

	adapterDir, err := directory.OpenAdapterDirectory(ctx, srv)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot open adapter directory: %v", err)
		return err
	}

	userDir, err := directory.OpenUserDirectory(ctx, srv)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot open user directory: %v", err)
		return err
	}

	roleDir, err := directory.OpenRoleDirectory(ctx, srv)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot open role directory: %v", err)
		return err
	}

	jobDir, err := directory.OpenJobDirectory(ctx, srv)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot open job directory: %v", err)
		return err
	}

	err = foojankd.New(logger, foojankd.Config{
		Consumer: consumer.New(logger, consumer.Config{
			Connection: srv.Conn(),
		}),
		Handler: handler.New(logger, handler.Config{
			Gateway:          gateway.New(srv),
			AgentDirectory:   agentDir,
			GatewayDirectory: gatewayDir,
			AdapterDirectory: adapterDir,
			UserDirectory:    userDir,
			RoleDirectory:    roleDir,
			JobDirectory:     jobDir,
			AccountKey:       accountKey,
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
		flags.Account,
	} {
		switch opt {
		case flags.ServerURL:
			v, ok := conf.String(opt)
			if !ok || v == "" {
				return errors.New("server URL not configured")
			}
		case flags.Account:
			v, ok := conf.String(opt)
			if !ok || v == "" {
				return errors.New("account not configured")
			}
		}
	}
	return nil
}
