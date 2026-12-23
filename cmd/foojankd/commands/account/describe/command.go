package describe

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/nats-io/jwt/v2"
	"github.com/urfave/cli/v3"

	"github.com/foohq/foojank/cmd/foojankd/flags"
	"github.com/foohq/foojank/internal/authdir"

	"github.com/foohq/foojank/cmd/foojankd/actions"
	"github.com/foohq/foojank/internal/config"
	"github.com/foohq/foojank/internal/formatter"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:      "describe",
		ArgsUsage: "<name>",
		Usage:     "Describe an account",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  flags.Format,
				Usage: "output format (ascii, json)",
			},
		},
		Before:          before,
		Action:          action,
		ShellComplete:   actions.CompleteAccountName,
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

func action(ctx context.Context, c *cli.Command) error {
	conf := actions.GetConfigFromContext(ctx)
	logger := actions.GetLoggerFromContext(ctx)

	format, _ := conf.String(flags.Format)
	noColor, _ := conf.Bool(flags.NoColor)

	if c.Args().Len() != 1 {
		logger.ErrorContext(ctx, "Command expects the following arguments: %s", c.ArgsUsage)
		return errors.New("not enough arguments")
	}

	name := c.Args().First()

	accountClaims, err := authdir.GetAccountJWT(name)
	if err != nil {
		if errors.Is(err, authdir.ErrAccountNotFound) {
			err = fmt.Errorf("%q not found", name)
		}
		logger.ErrorContext(ctx, "Cannot get account: %v", err)
		return err
	}

	accountJWT, _, err := authdir.ReadAccount(name)
	if err != nil {
		if errors.Is(err, authdir.ErrAccountNotFound) {
			err = fmt.Errorf("%q not found", name)
		}
		logger.ErrorContext(ctx, "Cannot get account: %v", err)
		return err
	}

	pubKey := accountClaims.Issuer
	issued := time.Unix(accountClaims.IssuedAt, 0)
	expires := time.Unix(accountClaims.Expires, 0)

	table := formatter.NewTable()
	table.SetHeader([]formatter.Cell{
		formatter.NewStringCell("NAME").WithBold(),
		formatter.NewStringCell("DESCRIPTION").WithBold(),
		formatter.NewStringCell("PUBLIC KEY").WithBold(),
		formatter.NewStringCell("JWT").WithBold(),
		formatter.NewStringCell("JETSTREAM LIMITS").WithBold(),
		formatter.NewStringCell("CREATED AT").WithBold(),
		formatter.NewStringCell("EXPIRES AT").WithBold(),
	})
	table.AddRow([]formatter.Cell{
		formatter.NewStringCell(accountClaims.Name),
		formatter.NewStringCell(accountClaims.Description),
		formatter.NewStringCell(pubKey),
		formatter.NewStringCell(accountJWT),
		formatter.NewStringSliceCell(formatLimits(accountClaims.Limits.JetStreamLimits)).WithSeparator("\n"),
		formatter.NewTimeCell(issued),
		formatter.NewTimeCell(expires).WithEmptyValue("never"),
	})

	err = formatter.NewFormatter(
		format,
		formatter.WithNoColor(noColor),
		formatter.WithOrientation(formatter.OrientationHorizontal),
		formatter.WithSortByColumn(0),
	).Write(os.Stdout, table)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot write formatted output: %v", err)
		return err
	}

	return nil
}

func formatLimits(limits jwt.JetStreamLimits) []string {
	return []string{
		"Disk Storage = " + strconv.FormatInt(limits.DiskStorage, 10),
		"Memory Storage = " + strconv.FormatInt(limits.MemoryStorage, 10),
	}
}

func validateConfiguration(_ *config.Config) error {
	return nil
}
