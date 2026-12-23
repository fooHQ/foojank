package list

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/foohq/foojank/cmd/foojankd/flags"
	"github.com/foohq/foojank/internal/authdir"

	"github.com/foohq/foojank/cmd/foojankd/actions"
	"github.com/foohq/foojank/internal/config"
	"github.com/foohq/foojank/internal/formatter"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "List accounts",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  flags.Format,
				Usage: "output format (ascii, json)",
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

	return ctx, nil
}

func action(ctx context.Context, _ *cli.Command) error {
	conf := actions.GetConfigFromContext(ctx)
	logger := actions.GetLoggerFromContext(ctx)

	format, _ := conf.String(flags.Format)
	noColor, _ := conf.Bool(flags.NoColor)

	accounts, err := authdir.ListAccounts()
	if err != nil {
		logger.ErrorContext(ctx, "Cannot list accounts: %v", err)
		return err
	}

	table := formatter.NewTable()
	table.SetHeader([]formatter.Cell{
		formatter.NewStringCell("NAME").WithBold(),
		formatter.NewStringCell("DESCRIPTION").WithBold(),
		formatter.NewStringCell("CREATED AT").WithBold(),
	})
	for _, account := range accounts {
		claims, err := authdir.GetAccountJWT(account)
		if err != nil {
			if errors.Is(err, authdir.ErrAccountNotFound) {
				err = fmt.Errorf("%q not found", account)
			}
			logger.ErrorContext(ctx, "Cannot get account: %v", err)
			return err
		}

		ts := time.Unix(claims.IssuedAt, 0)
		table.AddRow([]formatter.Cell{
			formatter.NewStringCell(claims.Name),
			formatter.NewStringCell(claims.Description),
			formatter.NewTimeCell(ts),
		})
	}

	err = formatter.NewFormatter(
		format,
		formatter.WithNoColor(noColor),
	).Write(os.Stdout, table)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot write formatted output: %v", err)
		return err
	}

	return nil
}

func validateConfiguration(_ *config.Config) error {
	return nil
}
