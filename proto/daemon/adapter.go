package daemon

import (
	"errors"
	"fmt"
	"io"
	"math"
	"sort"

	"github.com/dtn7/cboring"
)

// Adapter is an adapter as returned by the daemon.
type Adapter struct {
	ID          string
	Name        string
	Description string
	Gateway     Ref
	Host        string
	Port        int
	Config      map[string]any
	CreatedAt   int64
}

// MarshalCbor encodes the adapter as a CBOR array:
// [id, name, description, gateway, host, port, config, createdAt].
func (m *Adapter) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(8, w)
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

	err = cboring.WriteTextString(m.Host, w)
	if err != nil {
		return err
	}

	err = cboring.WriteInt(int64(m.Port), w)
	if err != nil {
		return err
	}

	err = writeAnyMap(m.Config, w)
	if err != nil {
		return err
	}

	return cboring.WriteInt(m.CreatedAt, w)
}

// UnmarshalCbor decodes the adapter from its CBOR representation.
func (m *Adapter) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 8 {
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

	host, err := cboring.ReadTextString(r)
	if err != nil {
		return err
	}

	port, err := cboring.ReadInt(r)
	if err != nil {
		return err
	}

	config, err := readAnyMap(r)
	if err != nil {
		return err
	}

	createdAt, err := cboring.ReadInt(r)
	if err != nil {
		return err
	}

	m.Host = host
	m.Port = int(port)
	m.Config = config
	m.CreatedAt = createdAt

	return nil
}

// writeAdapterSlice writes a slice of adapters as a definite-length CBOR array.
// Each adapter is encoded with Adapter.MarshalCbor.
func writeAdapterSlice(adapters []Adapter, w io.Writer) error {
	err := cboring.WriteArrayLength(uint64(len(adapters)), w)
	if err != nil {
		return err
	}

	for i := range adapters {
		err := adapters[i].MarshalCbor(w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readAdapterSlice reads a definite-length CBOR array of adapters. An empty
// array is decoded as a nil slice.
func readAdapterSlice(r io.Reader) ([]Adapter, error) {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	adapters := make([]Adapter, l)
	for i := range adapters {
		err := adapters[i].UnmarshalCbor(r)
		if err != nil {
			return nil, err
		}
	}

	return adapters, nil
}

// writeAnyMap writes a map of arbitrary values as a definite-length CBOR map.
// Keys are written in sorted order. A nil or empty map is an empty map.
func writeAnyMap(m map[string]any, w io.Writer) error {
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
		err = writeAny(m[k], w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readAnyMap reads a definite-length CBOR map of arbitrary values. An empty
// map is decoded as nil. Keys must be text strings.
func readAnyMap(r io.Reader) (map[string]any, error) {
	l, err := cboring.ReadMapPairLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	m := make(map[string]any, l)
	for range l {
		k, err := cboring.ReadTextString(r)
		if err != nil {
			return nil, err
		}

		v, err := readAny(r)
		if err != nil {
			return nil, err
		}
		m[k] = v
	}

	return m, nil
}

// writeAny writes one config value. Nil, booleans, strings, integers that fit
// in int64, floats, byte strings, arrays, and string-keyed maps are supported.
func writeAny(v any, w io.Writer) error {
	switch x := v.(type) {
	case nil:
		return cboring.WriteNull(w)
	case bool:
		return cboring.WriteBoolean(x, w)
	case string:
		return cboring.WriteTextString(x, w)
	case []byte:
		return cboring.WriteByteString(x, w)
	case int:
		return cboring.WriteInt(int64(x), w)
	case int8:
		return cboring.WriteInt(int64(x), w)
	case int16:
		return cboring.WriteInt(int64(x), w)
	case int32:
		return cboring.WriteInt(int64(x), w)
	case int64:
		return cboring.WriteInt(x, w)
	case uint:
		return writeUint(uint64(x), w)
	case uint8:
		return writeUint(uint64(x), w)
	case uint16:
		return writeUint(uint64(x), w)
	case uint32:
		return writeUint(uint64(x), w)
	case uint64:
		return writeUint(x, w)
	case float32:
		return cboring.WriteFloat64(float64(x), w)
	case float64:
		return cboring.WriteFloat64(x, w)
	case []any:
		err := cboring.WriteArrayLength(uint64(len(x)), w)
		if err != nil {
			return err
		}
		for _, item := range x {
			err := writeAny(item, w)
			if err != nil {
				return err
			}
		}
		return nil
	case map[string]any:
		return writeAnyMap(x, w)
	default:
		return fmt.Errorf("unsupported value type %T", v)
	}
}

func writeUint(n uint64, w io.Writer) error {
	if n > uint64(math.MaxInt64) {
		return fmt.Errorf("integer out of range")
	}
	return cboring.WriteInt(int64(n), w)
}

// readAny reads one config value. Integers are returned as int64. Floats are
// returned as float64. Simple values 20 and 21 are booleans; every other
// simple value is a float64 bit pattern, matching cboring.ReadFloat64. An
// empty array or map is returned as nil.
func readAny(r io.Reader) (any, error) {
	major, n, err := cboring.ReadMajors(r)
	if err != nil {
		if errors.Is(err, cboring.FlagNull) {
			return nil, nil
		}
		return nil, err
	}

	switch major {
	case cboring.UInt:
		if n > uint64(math.MaxInt64) {
			return nil, fmt.Errorf("integer out of range")
		}
		return int64(n), nil
	case cboring.NInt:
		if n > uint64(math.MaxInt64) {
			return nil, fmt.Errorf("integer out of range")
		}
		return ^int64(n), nil
	case cboring.ByteString:
		return cboring.ReadRawBytes(n, r)
	case cboring.TextString:
		b, err := cboring.ReadRawBytes(n, r)
		if err != nil {
			return nil, err
		}
		return string(b), nil
	case cboring.Array:
		if n == 0 {
			return nil, nil
		}
		items := make([]any, n)
		for i := range items {
			v, err := readAny(r)
			if err != nil {
				return nil, err
			}
			items[i] = v
		}
		return items, nil
	case cboring.Map:
		if n == 0 {
			return nil, nil
		}
		m := make(map[string]any, n)
		for range n {
			k, err := cboring.ReadTextString(r)
			if err != nil {
				return nil, err
			}
			v, err := readAny(r)
			if err != nil {
				return nil, err
			}
			m[k] = v
		}
		return m, nil
	case cboring.SimpleData:
		switch n {
		case 20:
			return false, nil
		case 21:
			return true, nil
		case 22:
			return nil, nil
		default:
			return math.Float64frombits(n), nil
		}
	default:
		return nil, fmt.Errorf("unsupported major type %d", major)
	}
}
