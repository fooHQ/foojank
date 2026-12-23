package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
)

const AgentKind = "agent"

func ParseAgentFile(file string) (*Agent, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	return ParseAgent(b)
}

func ParseAgent(b []byte) (*Agent, error) {
	var agent Agent
	err := json.Unmarshal(b, &agent)
	if err != nil {
		return nil, errors.Join(ErrParserError, err)
	}
	return &agent, nil
}

type Agent struct {
	data agentData
}

func (a *Agent) Kind() string {
	return a.data.Kind
}

func (a *Agent) Name() string {
	return a.data.Name
}

func (a *Agent) Servers() []string {
	if len(a.data.Servers) == 0 {
		return []string{}
	}
	return slices.Clone(a.data.Servers)
}

func (a *Agent) Commands() []AgentCommand {
	out := make([]AgentCommand, len(a.data.Commands))
	for i, cmd := range a.data.Commands {
		out[i] = AgentCommand{data: cloneAgentCommand(cmd)}
	}
	return out
}

func (a *Agent) Options() map[string]any {
	if len(a.data.Options) == 0 {
		return map[string]any{}
	}
	return maps.Clone(a.data.Options)
}

func (a *Agent) UnmarshalJSON(b []byte) error {
	var data agentData
	err := json.Unmarshal(b, &data)
	if err != nil {
		return err
	}
	if data.Kind != AgentKind {
		return fmt.Errorf("unexpected kind %q", data.Kind)
	}
	if data.Servers == nil {
		data.Servers = []string{}
	}
	if data.Commands == nil {
		data.Commands = []agentCommandData{}
	}
	for i := range data.Commands {
		if data.Commands[i].Arguments == nil {
			data.Commands[i].Arguments = []agentArgumentData{}
		}
	}
	if data.Options == nil {
		data.Options = map[string]any{}
	}
	a.data = data
	return nil
}

func (a *Agent) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.data)
}

type AgentCommand struct {
	data agentCommandData
}

func (c *AgentCommand) Name() string {
	return c.data.Name
}

func (c *AgentCommand) Description() string {
	return c.data.Description
}

func (c *AgentCommand) Arguments() []AgentArgument {
	out := make([]AgentArgument, len(c.data.Arguments))
	for i, arg := range c.data.Arguments {
		out[i] = AgentArgument{data: arg}
	}
	return out
}

type AgentArgument struct {
	data agentArgumentData
}

func (a *AgentArgument) Name() string {
	return a.data.Name
}

func (a *AgentArgument) Description() string {
	return a.data.Description
}

func (a *AgentArgument) Type() string {
	return a.data.Type
}

func (a *AgentArgument) Required() bool {
	return a.data.Required
}

type agentData struct {
	Kind     string             `json:"kind"`
	Name     string             `json:"name"`
	Servers  []string           `json:"servers"`
	Commands []agentCommandData `json:"commands"`
	Options  map[string]any     `json:"options"`
}

type agentCommandData struct {
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Arguments   []agentArgumentData `json:"arguments"`
}

type agentArgumentData struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
}

func cloneAgentCommand(cmd agentCommandData) agentCommandData {
	out := cmd
	out.Arguments = slices.Clone(cmd.Arguments)
	return out
}
