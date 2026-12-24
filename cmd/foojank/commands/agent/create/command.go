package create

import (
	"context"
	"errors"
	"os"
	"runtime"

	petname "github.com/dustinkirkland/golang-petname"
	"github.com/urfave/cli/v3"

	"github.com/foohq/foojank/clients/daemon"
	"github.com/foohq/foojank/cmd/foojank/actions"
	"github.com/foohq/foojank/cmd/foojank/flags"
	"github.com/foohq/foojank/internal/config"
	"github.com/foohq/foojank/internal/profile"
	protodaemon "github.com/foohq/foojank/proto/daemon"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:  "create",
		Usage: "Create an agent",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:      flags.Profile,
				Usage:     "profile file",
				TakesFile: true,
			},
			&cli.StringFlag{
				Name:  flags.Gateway,
				Usage: "gateway name",
			},
			&cli.StringFlag{
				Name:  flags.Name,
				Usage: "agent name",
			},
			&cli.StringFlag{
				Name:  flags.Description,
				Usage: "agent description",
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

	targetOS, _ := conf.String(flags.Os)
	targetArch, _ := conf.String(flags.Arch)
	gatewayName, _ := conf.String(flags.Gateway)
	agentName, _ := conf.String(flags.Name)
	agentDesc, _ := conf.String(flags.Description)
	profPath, _ := conf.String(flags.Profile)

	client := daemon.New(srv)

	prof, err := profile.ParseAgentFile(profPath)
	if err != nil {
		logger.ErrorContext(ctx, "Cannot parse profile %q: %v", profPath, err)
		return err
	}

	if agentName == "" {
		agentName = petname.Generate(2, "-")
	}

	if targetOS == "" {
		targetOS = runtime.GOOS
	}

	if targetArch == "" {
		targetArch = runtime.GOARCH
	}

	_, err = client.CreateAgent(ctx, protodaemon.CreateAgentRequest{
		Name:        agentName,
		Description: agentDesc,
		GatewayRef:  gatewayName,
		OS:          targetOS,
		Arch:        targetArch,
		Extra:       prof.Options(),
		Commands:    copyProfileCommands(prof.Commands()),
		Servers:     prof.Servers(),
	})
	if err != nil {
		logger.ErrorContext(ctx, "Cannot create agent: %v", err)
		return err
	}

	logger.InfoContext(ctx, "Agent %q has been created!", agentName)

	return nil
}

func copyProfileCommands(in []profile.AgentCommand) map[string]protodaemon.AgentCommand {
	out := make(map[string]protodaemon.AgentCommand, len(in))
	for _, command := range in {
		args := command.Arguments()
		copied := make([]protodaemon.AgentArgument, len(args))
		for i, arg := range args {
			copied[i] = protodaemon.AgentArgument{
				Name:        arg.Name(),
				Description: arg.Description(),
				Type:        arg.Type(),
				Required:    arg.Required(),
			}
		}

		out[command.Name()] = protodaemon.AgentCommand{
			Description: command.Description(),
			Arguments:   copied,
		}
	}
	return out
}

func validateConfiguration(conf *config.Config) error {
	for _, opt := range []string{
		flags.Profile,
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
