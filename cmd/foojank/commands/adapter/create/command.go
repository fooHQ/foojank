package create

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/foohq/foojank/cmd/foojank/flags"
	protodaemon "github.com/foohq/foojank/proto/daemon"

	"github.com/foohq/foojank/clients/daemon"
	"github.com/foohq/foojank/cmd/foojank/actions"
	"github.com/foohq/foojank/internal/config"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:  "create",
		Usage: "Create an adapter",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  flags.Name,
				Usage: "set adapter name",
			},
			&cli.StringFlag{
				Name:  flags.Description,
				Usage: "set adapter description",
			},
			&cli.StringFlag{
				Name:  flags.Gateway,
				Usage: "set adapter's gateway",
			},
			&cli.StringSliceFlag{
				Name:  flags.Variable,
				Usage: "set config variable (format: key=value)",
			},
			&cli.StringFlag{
				Name:  flags.ServerURL,
				Usage: "set server URL",
			},
			&cli.StringFlag{
				Name:      flags.ServerCertificate,
				Usage:     "set path to server's certificate",
				TakesFile: true,
			},
			&cli.StringFlag{
				Name:  flags.Credential,
				Usage: "set credential",
			},
			&cli.StringFlag{
				Name:  flags.ConfigDir,
				Usage: "set path to a configuration directory",
			},
		},
		Before:          before,
		Action:          action,
		ShellComplete:   actions.CompleteFlags,
		OnUsageError:    actions.UsageError,
		HideHelpCommand: true,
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

func action(ctx context.Context, _ *cli.Command) (err error) {
	conf := actions.GetConfigFromContext(ctx)
	logger := actions.GetLoggerFromContext(ctx)
	srv := actions.GetServerFromContext(ctx)

	adapterName, _ := conf.String(flags.Name)
	adapterDesc, _ := conf.String(flags.Description)
	gatewayRef, _ := conf.String(flags.Gateway)
	setVars, _ := conf.StringSlice(flags.Variable)

	client := daemon.New(srv)

	_, err = client.CreateAdapter(ctx, protodaemon.CreateAdapterRequest{
		Name:        adapterName,
		Description: adapterDesc,
		GatewayRef:  gatewayRef,
		Config:      parseKVPairs(setVars),
	})
	if err != nil {
		logger.ErrorContext(ctx, "Cannot create adapter: %v", err)
		return err
	}

	logger.InfoContext(ctx, "Adapter %q has been created!", adapterName)

	return nil
}

func parseKVPairs(pairs []string) map[string]any {
	env := make(map[string]any, len(pairs))
	for _, pair := range pairs {
		parts := strings.SplitN(pair, "=", 2)
		var v string
		if len(parts) > 1 {
			v = parts[1]
		}
		env[strings.TrimSpace(parts[0])] = v
	}
	return env
}

func validateConfiguration(conf *config.Config) error {
	for _, opt := range []string{
		flags.Name,
		flags.Gateway,
		flags.ServerURL,
		flags.Credential,
	} {
		switch opt {
		case flags.Name:
			v, ok := conf.String(opt)
			if !ok || v == "" {
				return errors.New("adapter name not configured")
			}
		case flags.Gateway:
			v, ok := conf.String(opt)
			if !ok || v == "" {
				return errors.New("gateway not configured")
			}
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
		}
	}
	return nil
}
