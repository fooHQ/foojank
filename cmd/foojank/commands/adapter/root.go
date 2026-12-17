package adapter

import (
	"github.com/urfave/cli/v3"

	"github.com/foohq/foojank/cmd/foojank/actions"

	"github.com/foohq/foojank/cmd/foojank/commands/adapter/create"
	"github.com/foohq/foojank/cmd/foojank/commands/adapter/describe"
	"github.com/foohq/foojank/cmd/foojank/commands/adapter/list"
	"github.com/foohq/foojank/cmd/foojank/commands/adapter/remove"
)

func NewCommand() *cli.Command {
	return &cli.Command{
		Name:  "adapter",
		Usage: "Manage adapters",
		Commands: []*cli.Command{
			create.NewCommand(),
			describe.NewCommand(),
			list.NewCommand(),
			remove.NewCommand(),
		},
		CommandNotFound: actions.CommandNotFound,
		OnUsageError:    actions.UsageError,
		HideHelpCommand: true,
	}
}
