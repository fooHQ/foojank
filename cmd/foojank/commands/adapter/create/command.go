package create

import (
	"context"
	"errors"
	"os"

	"github.com/urfave/cli/v3"

	"github.com/foohq/foojank/cmd/foojank/flags"
	protodaemon "github.com/foohq/foojank/proto/daemon"

	"github.com/foohq/foojank/clients/daemon"
	"github.com/foohq/foojank/cmd/foojank/actions"
	"github.com/foohq/foojank/internal/config"
	"github.com/foohq/foojank/internal/profile"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:  "create",
		Usage: "Create an adapter",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:      flags.Profile,
				Usage:     "profile file",
				TakesFile: true,
			},
			&cli.StringFlag{
				Name:  flags.Name,
				Usage: "adapter name",
			},
			&cli.StringFlag{
				Name:  flags.Description,
				Usage: "adapter description",
			},
			&cli.StringFlag{
				Name:  flags.Gateway,
				Usage: "gateway name",
			},
			&cli.StringFlag{
				Name:  flags.ServerURL,
				Usage: "server URL",
			},
			&cli.StringFlag{
				Name:      flags.ServerCertificate,
				Usage:     "server TLS certificate",
				TakesFile: true,
			},
			&cli.StringFlag{
				Name:  flags.Credential,
				Usage: "credential name",
			},
			&cli.StringFlag{
				Name:      flags.ConfigDir,
				Usage:     "configuration directory",
				TakesFile: true,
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
	profPath, _ := conf.String(flags.Profile)

	client := daemon.New(srv)

	prof, err := profile.ParseAdapterFile(profPath)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot parse profile %q: %v", profPath, err)
		return err
	}

	_, err = client.CreateAdapter(ctx, protodaemon.CreateAdapterRequest{
		Name:        adapterName,
		Description: adapterDesc,
		GatewayRef:  gatewayRef,
		Host:        prof.Bind().Host(),
		Port:        prof.Bind().Port(),
		Config:      prof.Options(),
	})
	if err != nil {
		logger.ErrorContext(ctx, "Cannot create adapter: %v", err)
		return err
	}

	logger.InfoContext(ctx, "Adapter %q has been created!", adapterName)

	return nil
}

func validateConfiguration(conf *config.Config) error {
	for _, opt := range []string{
		flags.Profile,
		flags.Name,
		flags.Gateway,
		flags.ServerURL,
		flags.Credential,
	} {
		switch opt {
		case flags.Profile:
			v, ok := conf.String(opt)
			if !ok || v == "" {
				return errors.New("profile not configured")
			}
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
