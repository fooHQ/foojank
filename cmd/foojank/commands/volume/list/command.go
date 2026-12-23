package list

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/foohq/foojank/clients/volume"
	"github.com/foohq/foojank/cmd/foojank/flags"

	"github.com/foohq/foojank/cmd/foojank/actions"
	"github.com/foohq/foojank/internal/config"
	"github.com/foohq/foojank/internal/formatter"
	"github.com/foohq/foojank/internal/path"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:      "list",
		ArgsUsage: "[volume:<file> ...]",
		Usage:     "List volumes or their contents",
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

func action(ctx context.Context, c *cli.Command) error {
	conf := actions.GetConfigFromContext(ctx)
	logger := actions.GetLoggerFromContext(ctx)
	srv := actions.GetServerFromContext(ctx)

	format, _ := conf.String(flags.Format)
	noColor, _ := conf.Bool(flags.NoColor)

	client := volume.New(srv)

	if c.NArg() == 0 {
		err := listVolumes(ctx, client, format, noColor)
		if err != nil {
			logger.ErrorContext(ctx, "Cannot get a list of volumes: %v", err)
			return err
		}
		return nil
	}

	for _, pth := range c.Args().Slice() {
		result, err := parsePath(pth)
		if err != nil {
			logger.ErrorContext(ctx, "Cannot parse path %q: %v", pth, err)
			return err
		}

		err = listVolume(ctx, client, format, noColor, result.Volume, result.FilePath)
		if err != nil {
			logger.ErrorContext(ctx, "Cannot list volume %q: %v", result.Volume, err)
			return err
		}
	}

	return nil
}

func listVolumes(ctx context.Context, client *volume.Client, format string, noColor bool) error {
	volumes, err := client.List(ctx)
	if err != nil {
		return err
	}

	table := formatter.NewTable()
	table.SetHeader([]formatter.Cell{
		formatter.NewStringCell("NAME").WithBold(),
		formatter.NewStringCell("SIZE").WithBold(),
		formatter.NewStringCell("DESCRIPTION").WithBold(),
	})
	for _, volume := range volumes {
		status, err := volume.Status(ctx)
		if err != nil {
			return err
		}

		table.AddRow([]formatter.Cell{
			formatter.NewStringCell(status.Name),
			formatter.NewSizeCell(status.Size),
			formatter.NewStringCell(status.Description),
		})
	}

	err = formatter.NewFormatter(
		format,
		formatter.WithNoColor(noColor),
	).Write(os.Stdout, table)
	if err != nil {
		return err
	}

	return nil
}

func listVolume(ctx context.Context, client *volume.Client, format string, noColor bool, name, pth string) error {
	volume, err := client.Get(ctx, name)
	if err != nil {
		return err
	}

	err = volume.Wait(ctx)
	if err != nil {
		return err
	}

	info, err := volume.Stat(pth)
	if err != nil {
		return err
	}

	table := formatter.NewTable()
	table.AddRow([]formatter.Cell{
		formatter.NewStringCell("TYPE").WithBold(),
		formatter.NewStringCell("NAME").WithBold(),
		formatter.NewStringCell("SIZE").WithBold(),
		formatter.NewStringCell("MODIFIED").WithBold(),
	})

	if info.IsDir() {
		files, err := volume.ReadDir(pth)
		if err != nil {
			return err
		}

		for _, file := range files {
			info, err := file.Info()
			if err != nil {
				return err
			}

			table.AddRow([]formatter.Cell{
				formatter.NewStringCell(formatTypeIndicator(info.IsDir())),
				formatter.NewStringCell(info.Name()),
				formatter.NewSizeCell(uint64(info.Size())),
				formatter.NewTimeCell(info.ModTime()),
			})
		}
	} else {
		table.AddRow([]formatter.Cell{
			formatter.NewStringCell(formatTypeIndicator(info.IsDir())),
			formatter.NewStringCell(info.Name()),
			formatter.NewSizeCell(uint64(info.Size())),
			formatter.NewTimeCell(info.ModTime()),
		})
	}

	err = formatter.NewFormatter(format, formatter.WithNoColor(noColor)).Write(os.Stdout, table)
	if err != nil {
		return err
	}

	return nil
}

func parsePath(pth string) (path.Path, error) {
	if !strings.Contains(pth, ":") {
		return path.Path{
			Volume:   pth,
			FilePath: "/",
		}, nil
	}
	return path.Parse(pth)
}

func formatTypeIndicator(isDir bool) string {
	if isDir {
		return "DIR"
	}
	return "FILE"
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
