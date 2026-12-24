package describe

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
		Name:      "describe",
		ArgsUsage: "<name>",
		Usage:     "Describe an agent",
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
		ShellComplete:   actions.CompleteAgentName,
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

func action(ctx context.Context, c *cli.Command) error {
	conf := actions.GetConfigFromContext(ctx)
	logger := actions.GetLoggerFromContext(ctx)
	srv := actions.GetServerFromContext(ctx)

	format, _ := conf.String(flags.Format)
	noColor, _ := conf.Bool(flags.NoColor)

	if c.Args().Len() != 1 {
		logger.ErrorContext(ctx, "Command expects the following arguments: %s", c.ArgsUsage)
		return errors.New("not enough arguments")
	}

	client := daemon.New(srv)

	agentName := c.Args().First()

	var agent protodaemon.Agent
	{
		resp, err := client.GetAgent(ctx, protodaemon.GetAgentRequest{
			AgentRef: agentName,
		})
		if err != nil {
			logger.ErrorContext(ctx, "Cannot get agent: %v", err)
			return err
		}

		agent = resp.Agent
	}

	gatewayName := agent.Gateway.Name
	if gatewayName == "" {
		gatewayName = agent.Gateway.ID
	}

	options := agent.Extra
	if options == nil {
		options = map[string]any{}
	}

	table := formatter.NewTable()
	table.SetHeader([]formatter.Cell{
		formatter.NewStringCell("ID").WithBold(),
		formatter.NewStringCell("NAME").WithBold(),
		formatter.NewStringCell("DESCRIPTION").WithBold(),
		formatter.NewStringCell("OS").WithBold(),
		formatter.NewStringCell("ARCH").WithBold(),
		formatter.NewStringCell("GATEWAY").WithBold(),
		formatter.NewStringCell("SERVERS").WithBold(),
		formatter.NewStringCell("JWT").WithBold(),
		formatter.NewStringCell("KEY").WithBold(),
		formatter.NewStringCell("CREATED AT").WithBold(),
		formatter.NewStringCell("OPTIONS").WithBold(),
	})

	table.AddRow([]formatter.Cell{
		formatter.NewStringCell(agent.ID),
		formatter.NewStringCell(agent.Name),
		formatter.NewStringCell(agent.Description),
		formatter.NewStringCell(agent.OS),
		formatter.NewStringCell(agent.Arch),
		formatter.NewStringCell(gatewayName),
		formatter.NewStringSliceCell(agent.Servers).WithSeparator("\n"),
		formatter.NewStringCell(agent.JWT),
		formatter.NewStringCell(agent.Key),
		formatter.NewTimeCell(time.Unix(agent.CreatedAt, 0)),
		formatter.NewJSONCell(options),
	})

	err := formatter.NewFormatter(
		format,
		formatter.WithNoColor(noColor),
		formatter.WithOrientation(formatter.OrientationHorizontal),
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
