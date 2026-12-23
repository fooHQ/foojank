package remove

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"

	"github.com/foohq/foojank/clients/volume"
	"github.com/foohq/foojank/cmd/foojank/flags"

	"github.com/foohq/foojank/cmd/foojank/actions"
	"github.com/foohq/foojank/internal/config"
	"github.com/foohq/foojank/internal/path"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:      "remove",
		ArgsUsage: "<volume>:<file>...",
		Usage:     "Remove files from a volume",
		Flags: []cli.Flag{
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
		Aliases:         []string{"rm"},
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
	logger := actions.GetLoggerFromContext(ctx)
	srv := actions.GetServerFromContext(ctx)

	client := volume.New(srv)

	if c.Args().Len() == 0 {
		logger.ErrorContext(ctx, "Command expects the following arguments: %s", c.ArgsUsage)
		return errors.New("not enough arguments")
	}

	for _, file := range c.Args().Slice() {
		filePath, err := path.Parse(file)
		if err != nil {
			logger.ErrorContext(ctx, "Invalid path %q: %v.", file, err)
			continue
		}

		if filePath.IsLocal() {
			logger.ErrorContext(ctx, "Path %q is a local path. Files can only be removed from a volume.", filePath)
			continue
		}

		err = removeFile(ctx, client, filePath.Volume, filePath.FilePath)
		if err != nil {
			logger.ErrorContext(ctx, "Cannot delete file %q from a volume %q: %v.", filePath.FilePath, filePath.Volume, err)
			continue
		}
	}

	return nil

}

func removeFile(ctx context.Context, client *volume.Client, name, file string) error {
	volume, err := client.Get(ctx, name)
	if err != nil {
		return err
	}
	defer func() {
		_ = volume.Close()
	}()

	err = volume.Wait(ctx)
	if err != nil {
		return err
	}

	info, err := volume.Stat(file)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return fmt.Errorf("file %q is a directory", file)
	}

	err = volume.Remove(file)
	if err != nil {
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
