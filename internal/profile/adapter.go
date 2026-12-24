package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
)

const AdapterKind = "adapter"

func ParseAdapterFile(file string) (*Adapter, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	return ParseAdapter(b)
}

func ParseAdapter(b []byte) (*Adapter, error) {
	var adapter Adapter
	err := json.Unmarshal(b, &adapter)
	if err != nil {
		return nil, errors.Join(ErrParserError, err)
	}
	return &adapter, nil
}

type Adapter struct {
	data adapterData
}

func (a *Adapter) Kind() string {
	return a.data.Kind
}

func (a *Adapter) Name() string {
	return a.data.Name
}

func (a *Adapter) Bind() AdapterBind {
	return AdapterBind{data: a.data.Bind}
}

func (a *Adapter) Options() map[string]any {
	if len(a.data.Options) == 0 {
		return map[string]any{}
	}
	return maps.Clone(a.data.Options)
}

func (a *Adapter) UnmarshalJSON(b []byte) error {
	var data adapterData
	err := json.Unmarshal(b, &data)
	if err != nil {
		return err
	}
	if data.Kind != AdapterKind {
		return fmt.Errorf("unexpected kind %q", data.Kind)
	}
	if data.Options == nil {
		data.Options = map[string]any{}
	}
	a.data = data
	return nil
}

func (a *Adapter) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.data)
}

type AdapterBind struct {
	data adapterBindData
}

func (b AdapterBind) Host() string {
	return b.data.Host
}

func (b AdapterBind) Port() int {
	return b.data.Port
}

type adapterData struct {
	Kind    string          `json:"kind"`
	Name    string          `json:"name"`
	Bind    adapterBindData `json:"bind"`
	Options map[string]any  `json:"options"`
}

type adapterBindData struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}
