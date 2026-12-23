package actions

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/foohq/foojank/clients/daemon"
	"github.com/foohq/foojank/clients/server"
	"github.com/foohq/foojank/cmd/foojank/flags"
	"github.com/foohq/foojank/internal/auth"
	"github.com/foohq/foojank/internal/authdir"
	"github.com/foohq/foojank/internal/formatter"
	"github.com/foohq/foojank/internal/profile"
	protodaemon "github.com/foohq/foojank/proto/daemon"
	protoinbox "github.com/foohq/foojank/proto/inbox"
)

const generateShellCompletionFlag = "--generate-shell-completion"

// IsShellCompletion reports whether the current process was invoked by a
// shell completion script.
func IsShellCompletion() bool {
	n := len(os.Args)
	return n > 0 && os.Args[n-1] == generateShellCompletionFlag
}

// CompleteAdapterName is a ShellComplete func for commands that take a single
// adapter name. Flags are still completed after a positional argument.
func CompleteAdapterName(ctx context.Context, c *cli.Command) {
	ctx, cancel := completionContext(ctx)
	defer cancel()
	completeName(ctx, c, listAdapterNames)
}

// CompleteAgentName is a ShellComplete func for commands that take a single
// agent name. Flags are still completed after a positional argument.
func CompleteAgentName(ctx context.Context, c *cli.Command) {
	ctx, cancel := completionContext(ctx)
	defer cancel()
	completeName(ctx, c, listAgentNames)
}

// CompleteGatewayName is a ShellComplete func for commands that take a single
// gateway name. Flags are still completed after a positional argument.
func CompleteGatewayName(ctx context.Context, c *cli.Command) {
	ctx, cancel := completionContext(ctx)
	defer cancel()
	completeName(ctx, c, listGatewayNames)
}

// CompleteProfileName is a ShellComplete func for commands that take a single
// profile name. Flags are still completed after a positional argument.
func CompleteProfileName(ctx context.Context, c *cli.Command) {
	ctx, cancel := completionContext(ctx)
	defer cancel()
	completeName(ctx, c, listProfileNames)
}

// CompleteCredentialName is a ShellComplete func for commands that take a single
// credential name. Flags are still completed after a positional argument.
func CompleteCredentialName(ctx context.Context, c *cli.Command) {
	ctx, cancel := completionContext(ctx)
	defer cancel()
	completeName(ctx, c, listCredentialNames)
}

// CompleteUserName is a ShellComplete func for commands that take a single
// user name. Flags are still completed after a positional argument.
func CompleteUserName(ctx context.Context, c *cli.Command) {
	ctx, cancel := completionContext(ctx)
	defer cancel()
	completeName(ctx, c, listUserNames)
}

// CompleteRoleName is a ShellComplete func for commands that take a single
// role name. Flags are still completed after a positional argument.
func CompleteRoleName(ctx context.Context, c *cli.Command) {
	ctx, cancel := completionContext(ctx)
	defer cancel()
	completeName(ctx, c, listRoleNames)
}

// CompleteJobID is a ShellComplete func for commands that take a single job
// ID. Flags are still completed after a positional argument.
func CompleteJobID(ctx context.Context, c *cli.Command) {
	ctx, cancel := completionContext(ctx)
	defer cancel()
	completeName(ctx, c, listJobIDs)
}

// CompleteCommandName is a ShellComplete func for commands that take a single
// agent command name. The names come from the agent selected by --agent.
// Flags are still completed after a positional argument.
func CompleteCommandName(ctx context.Context, c *cli.Command) {
	ctx, cancel := completionContext(ctx)
	defer cancel()
	completeName(ctx, c, listCommandNames)
}

// CompleteJobUsage completes the command usage.
// Before a command name is present, it completes command names for the agent
// selected by --agent. After a command name is present, it completes that
// command's arguments.
func CompleteJobUsage(ctx context.Context, c *cli.Command) {
	ctx, cancel := completionContext(ctx)
	defer cancel()
	completeJobUsage(ctx, c, listAgentCommands)
}

func completeJobUsage(
	ctx context.Context,
	c *cli.Command,
	commands func(context.Context) (map[string]protodaemon.AgentCommand, error),
) {
	token := completeToken()
	commandName := jobCommandName(c)

	if list, prefix, ok := flagValueCompleter(c, token); ok {
		lines, err := list(ctx)
		if err == nil {
			printCompletionLines(c, prefix, lines)
			return
		}
	}

	if commandName == "" {
		if strings.HasPrefix(token, "-") {
			printFlagCompletions(c, token)
			return
		}
		cmds, err := commands(ctx)
		if err != nil {
			return
		}
		printCompletionLines(c, "", commandNameLines(cmds))
		return
	}

	cmds, err := commands(ctx)
	if err != nil {
		return
	}
	command, ok := cmds[commandName]
	if !ok {
		return
	}
	printCommandArgumentCompletions(c, token, commandName, command.Arguments)
}

// jobCommandName returns the job command name from positional arguments.
// A trailing flag still being typed is ignored.
func jobCommandName(c *cli.Command) string {
	for _, arg := range c.Args().Slice() {
		if arg == "" || strings.HasPrefix(arg, "-") {
			continue
		}
		return arg
	}
	return ""
}

func printCommandArgumentCompletions(c *cli.Command, token, commandName string, args []protodaemon.AgentArgument) {
	if strings.HasPrefix(token, "-") {
		return
	}

	cur := token
	if token == commandName {
		cur = ""
	}

	lines := make([]string, 0, len(args))
	for _, arg := range args {
		if cur != "" && (!strings.HasPrefix(arg.Name, cur) || cur == arg.Name) {
			continue
		}
		line := completionLine(arg.Name, argumentDescription(arg))
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	sort.Strings(lines)
	printCompletionLines(c, "", lines)
}

func argumentDescription(arg protodaemon.AgentArgument) string {
	detail := arg.Type
	if arg.Required {
		if detail != "" {
			detail += ", required"
		} else {
			detail = "required"
		}
	}
	if arg.Description == "" {
		return detail
	}
	if detail == "" {
		return arg.Description
	}
	return arg.Description + " (" + detail + ")"
}

func completeName(ctx context.Context, c *cli.Command, list func(context.Context) ([]string, error)) {
	if completeFlagToken(ctx, c) {
		return
	}
	if c.Args().Len() > 0 {
		return
	}

	lines, err := list(ctx)
	if err != nil {
		return
	}
	printCompletionLines(c, "", lines)
}

// CompleteFlags is a ShellComplete func for commands that have no positional
// name argument. It emits flag suggestions and values for --agent, --gateway,
// --credential, --role, and --format.
func CompleteFlags(ctx context.Context, c *cli.Command) {
	ctx, cancel := completionContext(ctx)
	defer cancel()
	completeFlagToken(ctx, c)
}

func completionContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, 4*time.Second)
}

func completeFlagToken(ctx context.Context, c *cli.Command) bool {
	token := completeToken()
	if list, prefix, ok := flagValueCompleter(c, token); ok {
		lines, err := list(ctx)
		if err == nil {
			printCompletionLines(c, prefix, lines)
			return true
		}
		// Value lookup failed (server down, missing config). Fall through to
		// flag-name completion so TAB still does something useful.
	}
	if strings.HasPrefix(token, "-") {
		printFlagCompletions(c, token)
		return true
	}
	// A bare TAB does not send the empty word, so the last token is the command
	// name. Commands with no positional arguments recommend flags immediately.
	if c.ArgsUsage == "" {
		printFlagCompletions(c, "-")
		return true
	}
	return false
}

func completeToken() string {
	args := os.Args
	if n := len(args); n > 0 && args[n-1] == generateShellCompletionFlag {
		args = args[:n-1]
	}
	if len(args) == 0 {
		return ""
	}
	return args[len(args)-1]
}

func flagValueCompleter(c *cli.Command, token string) (list func(context.Context) ([]string, error), prefix string, ok bool) {
	if !strings.HasPrefix(token, "--") {
		return nil, "", false
	}
	body := strings.TrimPrefix(token, "--")
	name, _, hasEq := strings.Cut(body, "=")
	if !commandHasFlag(c, name) {
		return nil, "", false
	}
	switch name {
	case flags.Agent:
		list = listAgentNames
	case flags.Gateway:
		list = listGatewayNames
	case flags.Credential:
		list = listCredentialNames
	case flags.Role:
		list = listRoleNames
	case flags.Format:
		list = listFormatNames
	default:
		return nil, "", false
	}
	if hasEq {
		return list, "--" + name + "=", true
	}
	return list, "", true
}

func commandHasFlag(c *cli.Command, name string) bool {
	for _, flag := range completionFlags(c) {
		if vf, ok := flag.(cli.VisibleFlag); ok && !vf.IsVisible() {
			continue
		}
		if slices.Contains(flag.Names(), name) {
			return true
		}
	}
	return false
}

func printCompletionLines(c *cli.Command, prefix string, lines []string) {
	w := c.Root().Writer
	for _, line := range lines {
		if prefix == "" {
			_, _ = fmt.Fprintln(w, line)
			continue
		}
		name, desc, found := strings.Cut(line, ":")
		suggestion := prefix + name
		if found && desc != "" {
			suggestion += ":" + desc
		}
		_, _ = fmt.Fprintln(w, suggestion)
	}
}

func completionLine(name, description string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	description = strings.Join(strings.Fields(description), " ")
	if description == "" {
		return name
	}
	return name + ":" + description
}

// completionFlags is the command's own flags plus persistent flags inherited
// from ancestors. A custom ShellComplete replaces urfave's default completer,
// which includes those flags. The root --no-color flag is one of them.
func completionFlags(c *cli.Command) []cli.Flag {
	flags := make([]cli.Flag, 0, len(c.Flags)+4)
	flags = append(flags, c.Flags...)
	for _, flag := range c.VisiblePersistentFlags() {
		if flagAlreadyPresent(flags, flag) {
			continue
		}
		flags = append(flags, flag)
	}
	return flags
}

func flagAlreadyPresent(flags []cli.Flag, flag cli.Flag) bool {
	names := flag.Names()
	if len(names) == 0 {
		return false
	}
	for _, existing := range flags {
		if slices.Contains(existing.Names(), names[0]) {
			return true
		}
	}
	return false
}

func printFlagCompletions(c *cli.Command, lastArg string) {
	cur := strings.TrimLeft(lastArg, "-")
	w := c.Root().Writer
	for _, flag := range completionFlags(c) {
		if vf, ok := flag.(cli.VisibleFlag); ok && !vf.IsVisible() {
			continue
		}
		names := flag.Names()
		if len(names) == 0 {
			continue
		}
		name := strings.TrimSpace(names[0])
		nDashes := 2
		if len(name) == 1 {
			nDashes = 1
		}
		if strings.HasPrefix(lastArg, "--") && nDashes == 1 {
			continue
		}
		if !strings.HasPrefix(name, cur) || cur == name {
			continue
		}
		suggestion := strings.Repeat("-", nDashes) + name
		if doc, ok := flag.(cli.DocGenerationFlag); ok {
			if usage := doc.GetUsage(); usage != "" {
				suggestion += ":" + usage
			}
		}
		_, _ = fmt.Fprintln(w, suggestion)
	}
}

func listAdapterNames(ctx context.Context) ([]string, error) {
	client, err := daemonClient(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := client.ListAdapters(ctx, protodaemon.ListAdaptersRequest{})
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(resp.Adapters))
	for _, adapter := range resp.Adapters {
		line := completionLine(adapter.Name, adapter.Description)
		if line == "" {
			continue
		}
		names = append(names, line)
	}
	sort.Strings(names)
	return names, nil
}

func listAgentNames(ctx context.Context) ([]string, error) {
	client, err := daemonClient(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := client.ListAgents(ctx, protodaemon.ListAgentsRequest{})
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(resp.Agents))
	for _, agent := range resp.Agents {
		line := completionLine(agent.Name, agent.Description)
		if line == "" {
			continue
		}
		names = append(names, line)
	}
	sort.Strings(names)
	return names, nil
}

func listGatewayNames(ctx context.Context) ([]string, error) {
	client, err := daemonClient(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := client.ListGateways(ctx, protodaemon.ListGatewaysRequest{})
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(resp.Gateways))
	for _, gateway := range resp.Gateways {
		line := completionLine(gateway.Name, gateway.Description)
		if line == "" {
			continue
		}
		names = append(names, line)
	}
	sort.Strings(names)
	return names, nil
}

func listUserNames(ctx context.Context) ([]string, error) {
	client, err := daemonClient(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := client.ListUsers(ctx, protodaemon.ListUsersRequest{})
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(resp.Users))
	for _, user := range resp.Users {
		line := completionLine(user.Name, user.Description)
		if line == "" {
			continue
		}
		names = append(names, line)
	}
	sort.Strings(names)
	return names, nil
}

func listRoleNames(ctx context.Context) ([]string, error) {
	client, err := daemonClient(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := client.ListRoles(ctx, protodaemon.ListRolesRequest{})
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(resp.Roles))
	for _, role := range resp.Roles {
		line := completionLine(role.Name, role.Description)
		if line == "" {
			continue
		}
		names = append(names, line)
	}
	sort.Strings(names)
	return names, nil
}

func listAgentCommands(ctx context.Context) (map[string]protodaemon.AgentCommand, error) {
	conf := GetConfigFromContext(ctx)
	agentName, ok := conf.String(flags.Agent)
	if !ok || agentName == "" {
		return nil, errors.New("agent not configured")
	}

	client, err := daemonClient(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := client.ListCommands(ctx, protodaemon.ListCommandsRequest{
		AgentRef: agentName,
	})
	if err != nil {
		return nil, err
	}
	if resp.Commands == nil {
		return map[string]protodaemon.AgentCommand{}, nil
	}
	return resp.Commands, nil
}

func listCommandNames(ctx context.Context) ([]string, error) {
	commands, err := listAgentCommands(ctx)
	if err != nil {
		return nil, err
	}
	return commandNameLines(commands), nil
}

func commandNameLines(commands map[string]protodaemon.AgentCommand) []string {
	names := make([]string, 0, len(commands))
	for name, command := range commands {
		line := completionLine(name, command.Description)
		if line == "" {
			continue
		}
		names = append(names, line)
	}
	sort.Strings(names)
	return names
}

func listJobIDs(ctx context.Context) ([]string, error) {
	client, err := daemonClient(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := client.ListJobs(ctx, protodaemon.ListJobsRequest{})
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(resp.Jobs))
	for _, job := range resp.Jobs {
		line := completionLine(job.ID, "")
		if line == "" {
			continue
		}
		names = append(names, line)
	}
	sort.Strings(names)
	return names, nil
}

func listFormatNames(_ context.Context) ([]string, error) {
	return []string{formatter.FormatASCII, formatter.FormatJSON}, nil
}

func listCredentialNames(_ context.Context) ([]string, error) {
	names, err := authdir.ListUsers()
	if err != nil {
		return nil, err
	}
	sort.Strings(names)

	lines := make([]string, 0, len(names))
	for _, name := range names {
		line := completionLine(name, "")
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func listProfileNames(ctx context.Context) ([]string, error) {
	v := ctx.Value(profilesKey)
	if v == nil {
		return nil, errors.New("profiles not loaded")
	}
	profs, ok := v.(*profile.Profiles)
	if !ok {
		return nil, errors.New("profiles not loaded")
	}

	names := profs.List()
	sort.Strings(names)

	lines := make([]string, 0, len(names))
	for _, name := range names {
		line := completionLine(name, "")
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func daemonClient(ctx context.Context) (*daemon.Client, error) {
	conf := GetConfigFromContext(ctx)

	serverURL, _ := conf.String(flags.ServerURL)
	if serverURL == "" {
		return nil, errors.New("server URL not configured")
	}
	serverCert, _ := conf.String(flags.ServerCertificate)
	credsName, _ := conf.String(flags.Credential)

	user, err := authdir.GetUser(credsName)
	if err != nil {
		if errors.Is(err, authdir.ErrUserNotFound) {
			err = fmt.Errorf("%q not found", credsName)
		}
		return nil, err
	}

	if auth.IsDummyUserJWT(user.Claims()) {
		err := fmt.Errorf("%q has not been activated", user.Claims().Name)
		return nil, err
	}

	userJWT := user.JWT()
	userSeed, err := user.KeyPair().Seed()
	if err != nil {
		return nil, err
	}

	srv, err := server.New(
		ctx,
		[]string{serverURL},
		userJWT,
		string(userSeed),
		server.WithServerCert(serverCert),
		server.WithOnConnect(daemon.IssueUserJWT),
		server.WithInboxPrefix(protoinbox.Prefix(user.PublicKey())),
	)
	if err != nil {
		return nil, err
	}

	return daemon.New(srv), nil
}
