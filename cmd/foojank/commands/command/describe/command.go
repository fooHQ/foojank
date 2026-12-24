package describe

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
	"github.com/foohq/foojank/internal/formatter"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:      "describe",
		ArgsUsage: "<name>",
		Usage:     "Describe a command",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  flags.Agent,
				Usage: "agent that owns the command",
			},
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
		ShellComplete:   actions.CompleteCommandName,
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
	agentName, _ := conf.String(flags.Agent)

	if c.Args().Len() != 1 {
		logger.ErrorContext(ctx, "Command expects the following arguments: %s", c.ArgsUsage)
		return errors.New("not enough arguments")
	}

	client := daemon.New(srv)

	commandName := c.Args().First()

	var command protodaemon.AgentCommand
	{
		resp, err := client.GetCommand(ctx, protodaemon.GetCommandRequest{
			AgentRef: agentName,
			Name:     commandName,
		})
		if err != nil {
			logger.ErrorContext(ctx, "Cannot get command: %v", err)
			return err
		}

		command = resp.Command
	}

	table := formatter.NewTable()
	table.SetHeader([]formatter.Cell{
		formatter.NewStringCell("NAME").WithBold(),
		formatter.NewStringCell("DESCRIPTION").WithBold(),
		formatter.NewStringCell("ARGUMENTS").WithBold(),
	})
	table.AddRow([]formatter.Cell{
		formatter.NewStringCell(commandName),
		formatter.NewStringCell(command.Description),
		formatter.NewStringSliceCell(formatArguments(command.Arguments)).WithSeparator("\n"),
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

func formatArguments(args []protodaemon.AgentArgument) []string {
	lines := make([]string, 0, len(args))
	for _, arg := range args {
		line := arg.Name

		var extras []string
		if arg.Type != "" {
			extras = append(extras, arg.Type)
		}
		if arg.Required {
			extras = append(extras, "required")
		}
		if len(extras) > 0 {
			line += " (" + strings.Join(extras, ", ") + ")"
		}
		if arg.Description != "" {
			line += ": " + arg.Description
		}
		lines = append(lines, line)
	}
	return lines
}

func validateConfiguration(conf *config.Config) error {
	for _, opt := range []string{
		flags.Agent,
		flags.ServerURL,
		flags.Credential,
	} {
		switch opt {
		case flags.Agent:
			v, ok := conf.String(opt)
			if !ok || v == "" {
				return errors.New("agent not configured")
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
