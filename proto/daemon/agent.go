package daemon

import (
	"errors"
	"io"
	"sort"

	"github.com/dtn7/cboring"
)

// Agent is an agent as returned by the daemon.
type Agent struct {
	ID          string
	Name        string
	Description string
	Gateway     Ref
	OS          string
	Arch        string
	JWT         string
	Key         string
	Extra       map[string]any
	Commands    map[string]AgentCommand
	Servers     []string
	CreatedAt   int64
}

// MarshalCbor encodes the agent as a CBOR array:
// [id, name, description, gateway, os, arch, jwt, key, extra, commands, servers, createdAt].
func (m *Agent) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(12, w)
	if err != nil {
		return err
	}

	for _, s := range []string{m.ID, m.Name, m.Description} {
		err := cboring.WriteTextString(s, w)
		if err != nil {
			return err
		}
	}

	err = m.Gateway.MarshalCbor(w)
	if err != nil {
		return err
	}

	for _, s := range []string{m.OS, m.Arch, m.JWT, m.Key} {
		err := cboring.WriteTextString(s, w)
		if err != nil {
			return err
		}
	}

	err = writeAnyMap(m.Extra, w)
	if err != nil {
		return err
	}

	err = writeSortedMap(m.Commands, (*AgentCommand).MarshalCbor, w)
	if err != nil {
		return err
	}

	err = writeStringSlice(m.Servers, w)
	if err != nil {
		return err
	}

	return cboring.WriteInt(m.CreatedAt, w)
}

// UnmarshalCbor decodes the agent from its CBOR representation.
func (m *Agent) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 12 {
		return errors.New("invalid message array length")
	}

	for _, f := range []*string{&m.ID, &m.Name, &m.Description} {
		s, err := cboring.ReadTextString(r)
		if err != nil {
			return err
		}
		*f = s
	}

	err = m.Gateway.UnmarshalCbor(r)
	if err != nil {
		return err
	}

	for _, f := range []*string{&m.OS, &m.Arch, &m.JWT, &m.Key} {
		s, err := cboring.ReadTextString(r)
		if err != nil {
			return err
		}
		*f = s
	}

	extra, err := readAnyMap(r)
	if err != nil {
		return err
	}

	commands, err := readSortedMap((*AgentCommand).UnmarshalCbor, r)
	if err != nil {
		return err
	}

	servers, err := readStringSlice(r)
	if err != nil {
		return err
	}

	createdAt, err := cboring.ReadInt(r)
	if err != nil {
		return err
	}

	m.Extra = extra
	m.Commands = commands
	m.Servers = servers
	m.CreatedAt = createdAt

	return nil
}

// AgentCommand is a command an agent exposes.
type AgentCommand struct {
	Description string
	Arguments   []AgentArgument
}

// MarshalCbor encodes the command as a CBOR array: [description, arguments].
func (m *AgentCommand) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(2, w)
	if err != nil {
		return err
	}

	err = cboring.WriteTextString(m.Description, w)
	if err != nil {
		return err
	}

	return writeAgentArguments(m.Arguments, w)
}

// UnmarshalCbor decodes the command from its CBOR representation.
func (m *AgentCommand) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 2 {
		return errors.New("invalid message array length")
	}

	description, err := cboring.ReadTextString(r)
	if err != nil {
		return err
	}

	arguments, err := readAgentArguments(r)
	if err != nil {
		return err
	}

	m.Description = description
	m.Arguments = arguments

	return nil
}

// AgentArgument is an argument accepted by an agent command.
type AgentArgument struct {
	Name        string
	Description string
	Type        string
	Required    bool
}

// MarshalCbor encodes the argument as a CBOR array:
// [name, description, type, required].
func (m *AgentArgument) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(4, w)
	if err != nil {
		return err
	}

	for _, s := range []string{m.Name, m.Description, m.Type} {
		err := cboring.WriteTextString(s, w)
		if err != nil {
			return err
		}
	}

	return cboring.WriteBoolean(m.Required, w)
}

// UnmarshalCbor decodes the argument from its CBOR representation.
func (m *AgentArgument) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 4 {
		return errors.New("invalid message array length")
	}

	for _, f := range []*string{&m.Name, &m.Description, &m.Type} {
		s, err := cboring.ReadTextString(r)
		if err != nil {
			return err
		}
		*f = s
	}

	required, err := cboring.ReadBoolean(r)
	if err != nil {
		return err
	}
	m.Required = required

	return nil
}

// writeAgentArguments writes arguments as a definite-length CBOR array.
func writeAgentArguments(args []AgentArgument, w io.Writer) error {
	err := cboring.WriteArrayLength(uint64(len(args)), w)
	if err != nil {
		return err
	}

	for i := range args {
		err := args[i].MarshalCbor(w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readAgentArguments reads a definite-length CBOR array of arguments. An empty
// array is decoded as a nil slice.
func readAgentArguments(r io.Reader) ([]AgentArgument, error) {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	args := make([]AgentArgument, l)
	for i := range args {
		err := args[i].UnmarshalCbor(r)
		if err != nil {
			return nil, err
		}
	}

	return args, nil
}

// writeSortedMap writes a map as a definite-length CBOR map. Keys are written
// in sorted order for deterministic output. A nil or empty map is an empty map.
func writeSortedMap[T any](m map[string]T, write func(*T, io.Writer) error, w io.Writer) error {
	err := cboring.WriteMapPairLength(uint64(len(m)), w)
	if err != nil {
		return err
	}

	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		err := cboring.WriteTextString(k, w)
		if err != nil {
			return err
		}

		v := m[k]
		err = write(&v, w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readSortedMap reads a definite-length CBOR map. An empty map is decoded as nil.
func readSortedMap[T any](read func(*T, io.Reader) error, r io.Reader) (map[string]T, error) {
	l, err := cboring.ReadMapPairLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	m := make(map[string]T, l)
	for range l {
		k, err := cboring.ReadTextString(r)
		if err != nil {
			return nil, err
		}

		var v T
		err = read(&v, r)
		if err != nil {
			return nil, err
		}
		m[k] = v
	}

	return m, nil
}
