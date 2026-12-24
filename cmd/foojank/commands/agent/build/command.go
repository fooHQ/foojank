package build

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/foohq/foojank/clients/daemon"
	"github.com/foohq/foojank/cmd/foojank/actions"
	"github.com/foohq/foojank/cmd/foojank/flags"
	"github.com/foohq/foojank/internal/builder"
	"github.com/foohq/foojank/internal/config"
	protodaemon "github.com/foohq/foojank/proto/daemon"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:      "build",
		ArgsUsage: "<name>",
		Usage:     "Build an agent",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:      flags.SourceDir,
				Usage:     "source directory",
				TakesFile: true,
			},
			&cli.StringFlag{
				Name:  flags.Os,
				Usage: "target OS",
			},
			&cli.StringFlag{
				Name:  flags.Arch,
				Usage: "target architecture",
			},
			&cli.StringFlag{
				Name:      flags.Output,
				Usage:     "output file",
				Aliases:   []string{"o"},
				TakesFile: true,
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

func action(ctx context.Context, c *cli.Command) (err error) {
	conf := actions.GetConfigFromContext(ctx)
	logger := actions.GetLoggerFromContext(ctx)
	srv := actions.GetServerFromContext(ctx)

	outputName, _ := conf.String(flags.Output)
	sourceDir, _ := conf.String(flags.SourceDir)
	targetOS, _ := conf.String(flags.Os)
	targetArch, _ := conf.String(flags.Arch)

	if c.Args().Len() < 1 {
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

	if outputName == "" {
		outputName = agent.Name
	}

	outputPath := createTargetPath(targetOS, outputName)

	optionsPath, err := writeAgentOptions(agent.Extra)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot write agent options: %v", err)
		return err
	}
	defer func() {
		_ = os.Remove(optionsPath)
	}()

	servers := strings.Join(agent.Servers, ",")

	output, err := builder.Run(ctx, sourceDir, map[string]string{
		builder.OS:           targetOS,
		builder.Arch:         targetArch,
		builder.Target:       outputPath,
		builder.AgentID:      agent.ID,
		builder.AgentName:    agent.Name,
		builder.AgentServers: servers,
		builder.AgentOptions: optionsPath,
		builder.GatewayID:    agent.Gateway.ID,
		builder.UserJWT:      agent.JWT,
		builder.UserKey:      agent.Key,
	})
	if err != nil {
		lines := strings.SplitSeq(output, "\n")
		for line := range lines {
			if line == "" {
				continue
			}
			logger.ErrorContext(ctx, "%s", line)
		}
		logger.ErrorContext(ctx, "Build failed: %v", err)
		// Return a generic error instead of "err".
		// Err can be of type exit.ExitError, which is apparently printed to stderr by cli.
		return errors.New("build failed")
	}
	defer func() {
		if err == nil {
			return
		}
		err := os.Remove(outputPath)
		if err != nil {
			logger.WarnContext(ctx, "Cannot remove executable file %q: %v", outputPath, err)
		}
	}()

	logger.InfoContext(ctx, "Agent %q has been built - %s!", agentName, outputPath)

	return nil
}

func writeAgentOptions(options map[string]any) (string, error) {
	if options == nil {
		options = make(map[string]any)
	}

	b, err := json.Marshal(options)
	if err != nil {
		return "", err
	}

	name, err := createTempFile()
	if err != nil {
		return "", err
	}

	err = os.WriteFile(name, b, 0600)
	if err != nil {
		_ = os.Remove(name)
		return "", err
	}

	return name, nil
}

func createTempFile() (string, error) {
	f, err := os.CreateTemp("", "fj-agent-options-*.json")
	if err != nil {
		return "", err
	}
	defer func() {
		_ = f.Close()
	}()
	return f.Name(), nil
}

func createTargetPath(os, name string) string {
	if os == "windows" && filepath.Ext(name) != ".exe" {
		name += ".exe"
	}
	pwd, err := filepath.Abs(".")
	if err != nil {
		return name
	}
	return filepath.Join(pwd, name)
}

func validateConfiguration(conf *config.Config) error {
	for _, opt := range []string{
		flags.SourceDir,
		flags.Os,
		flags.Arch,
		flags.ServerURL,
		flags.Credential,
	} {
		switch opt {
		case flags.SourceDir:
			v, ok := conf.String(opt)
			if !ok || v == "" {
				return errors.New("source directory not configured")
			}
		case flags.Os:
			v, ok := conf.String(opt)
			if !ok || v == "" {
				return errors.New("os not configured")
			}
		case flags.Arch:
			v, ok := conf.String(opt)
			if !ok || v == "" {
				return errors.New("arch not configured")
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
