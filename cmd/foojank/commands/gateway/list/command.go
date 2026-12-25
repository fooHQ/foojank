package list

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/foohq/foojank/cmd/foojank/flags"
	protodaemon "github.com/foohq/foojank/proto/daemon"

	"github.com/foohq/foojank/clients/daemon"
	"github.com/foohq/foojank/cmd/foojank/actions"
	"github.com/foohq/foojank/internal/config"
	"github.com/foohq/foojank/internal/formatter"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "List gateways",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  flags.Format,
				Usage: "output format (ascii, json)",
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
		Aliases:         []string{"ls"},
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

func action(ctx context.Context, _ *cli.Command) error {
	conf := actions.GetConfigFromContext(ctx)
	logger := actions.GetLoggerFromContext(ctx)
	srv := actions.GetServerFromContext(ctx)

	format, _ := conf.String(flags.Format)
	noColor, _ := conf.Bool(flags.NoColor)

	client := daemon.New(srv)

	var gateways []protodaemon.Gateway
	{
		resp, err := client.ListGateways(ctx, protodaemon.ListGatewaysRequest{})
		if err != nil {
			logger.ErrorContext(ctx, "Cannot get a list of gateways: %v", err)
			return err
		}

		gateways = resp.Gateways
	}

	table := formatter.NewTable()
	table.SetHeader([]formatter.Cell{
		formatter.NewStringCell("NAME").WithBold(),
		formatter.NewStringCell("DESCRIPTION").WithBold(),
		formatter.NewStringCell("CREATED AT").WithBold(),
	})
	for _, gateway := range gateways {
		table.AddRow([]formatter.Cell{
			formatter.NewStringCell(gateway.Name),
			formatter.NewStringCell(gateway.Description),
			formatter.NewTimeCell(time.Unix(gateway.CreatedAt, 0)).WithFormat("relative"),
		})
	}

	err := formatter.NewFormatter(
		format,
		formatter.WithNoColor(noColor),
		formatter.WithSortByColumn(2, 0),
	).Write(os.Stdout, table)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot write formatted output: %v", err)
		return err
	}

	return nil
}

func validateConfiguration(conf *config.Config) error {
	for _, opt := range []string{
		flags.ServerURL,
		flags.Credential,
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
		}
	}
	return nil
}
