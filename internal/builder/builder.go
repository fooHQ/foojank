package builder

import (
	"context"
	"fmt"
	"os"
	"os/exec"
)

const (
	OS           = "OS"
	Arch         = "ARCH"
	Target       = "TARGET"
	AgentID      = "FJ_AGENT_ID"
	AgentName    = "FJ_AGENT_NAME"
	AgentServers = "FJ_AGENT_SERVERS"
	AgentOptions = "FJ_AGENT_OPTIONS"
	GatewayID    = "FJ_GATEWAY_ID"
	UserJWT      = "FJ_USER_JWT"
	UserKey      = "FJ_USER_KEY"
)

func Run(ctx context.Context, dir string, env map[string]string) (string, error) {
	result, err := devboxRun(ctx, dir, "build", env)
	if err != nil {
		return result, err
	}

	return result, nil
}

func devboxRun(ctx context.Context, dir, script string, env map[string]string) (string, error) {
	environ := os.Environ()
	for name, value := range env {
		environ = append(environ, fmt.Sprintf("%s=%s", name, value))
	}

	cmd := exec.CommandContext(ctx, "devbox", "run", script)
	cmd.Dir = dir
	cmd.Env = environ
	b, err := cmd.CombinedOutput()
	return string(b), err
}
