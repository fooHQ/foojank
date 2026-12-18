// Package gateway provides functions for marshaling and unmarshaling messages.
package gateway

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"

	"github.com/dtn7/cboring"
)

var (
	// ErrUnknownType is returned by Marshal when the given value is not a
	// known message type.
	ErrUnknownType = errors.New("unknown message type")
	// ErrUnknownTag is returned by Unmarshal when the encoded type tag does
	// not correspond to a known message type.
	ErrUnknownTag = errors.New("unknown message tag")
)

// Payload type tags used to discriminate the message type on the wire.
const (
	tagRegisterAgentRequest uint64 = iota + 1
	tagRegisterAgentResponse
	tagUnregisterAgentRequest
	tagUnregisterAgentResponse
	tagCreateJobRequest
	tagCreateJobResponse
	tagCancelJobRequest
	tagCancelJobResponse
	tagJobInputRequest
	tagJobInputResponse
	tagJobOutputRequest
	tagJobOutputResponse
	tagRegisterAdapterRequest
	tagRegisterAdapterResponse
	tagUnregisterAdapterRequest
	tagUnregisterAdapterResponse
)

// Marshal serializes the given message into a CBOR-encoded byte slice. It
// accepts either a value or a pointer of a known message type.
//
// The message is encoded as a CBOR array of two elements:
//
//	[type tag (uint), payload]
func Marshal(message any) ([]byte, error) {
	var tag uint64
	var payload cboring.CborMarshaler

	switch v := message.(type) {
	case RegisterAgentRequest:
		tag, payload = tagRegisterAgentRequest, &v
	case *RegisterAgentRequest:
		tag, payload = tagRegisterAgentRequest, v
	case RegisterAgentResponse:
		tag, payload = tagRegisterAgentResponse, &v
	case *RegisterAgentResponse:
		tag, payload = tagRegisterAgentResponse, v
	case UnregisterAgentRequest:
		tag, payload = tagUnregisterAgentRequest, &v
	case *UnregisterAgentRequest:
		tag, payload = tagUnregisterAgentRequest, v
	case UnregisterAgentResponse:
		tag, payload = tagUnregisterAgentResponse, &v
	case *UnregisterAgentResponse:
		tag, payload = tagUnregisterAgentResponse, v
	case CreateJobRequest:
		tag, payload = tagCreateJobRequest, &v
	case *CreateJobRequest:
		tag, payload = tagCreateJobRequest, v
	case CreateJobResponse:
		tag, payload = tagCreateJobResponse, &v
	case *CreateJobResponse:
		tag, payload = tagCreateJobResponse, v
	case CancelJobRequest:
		tag, payload = tagCancelJobRequest, &v
	case *CancelJobRequest:
		tag, payload = tagCancelJobRequest, v
	case CancelJobResponse:
		tag, payload = tagCancelJobResponse, &v
	case *CancelJobResponse:
		tag, payload = tagCancelJobResponse, v
	case JobInputRequest:
		tag, payload = tagJobInputRequest, &v
	case *JobInputRequest:
		tag, payload = tagJobInputRequest, v
	case JobInputResponse:
		tag, payload = tagJobInputResponse, &v
	case *JobInputResponse:
		tag, payload = tagJobInputResponse, v
	case JobOutputRequest:
		tag, payload = tagJobOutputRequest, &v
	case *JobOutputRequest:
		tag, payload = tagJobOutputRequest, v
	case JobOutputResponse:
		tag, payload = tagJobOutputResponse, &v
	case *JobOutputResponse:
		tag, payload = tagJobOutputResponse, v
	case RegisterAdapterRequest:
		tag, payload = tagRegisterAdapterRequest, &v
	case *RegisterAdapterRequest:
		tag, payload = tagRegisterAdapterRequest, v
	case RegisterAdapterResponse:
		tag, payload = tagRegisterAdapterResponse, &v
	case *RegisterAdapterResponse:
		tag, payload = tagRegisterAdapterResponse, v
	case UnregisterAdapterRequest:
		tag, payload = tagUnregisterAdapterRequest, &v
	case *UnregisterAdapterRequest:
		tag, payload = tagUnregisterAdapterRequest, v
	case UnregisterAdapterResponse:
		tag, payload = tagUnregisterAdapterResponse, &v
	case *UnregisterAdapterResponse:
		tag, payload = tagUnregisterAdapterResponse, v
	default:
		return nil, ErrUnknownType
	}

	var buf bytes.Buffer

	err := cboring.WriteArrayLength(2, &buf)
	if err != nil {
		return nil, err
	}

	err = cboring.WriteUInt(tag, &buf)
	if err != nil {
		return nil, err
	}

	err = payload.MarshalCbor(&buf)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// Unmarshal deserializes the given CBOR-encoded byte slice into a message.
// The returned value can be type-asserted to the specific message type.
func Unmarshal(b []byte) (any, error) {
	r := bytes.NewReader(b)

	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return nil, err
	}
	if l != 2 {
		return nil, errors.New("invalid message array length")
	}

	tag, err := cboring.ReadUInt(r)
	if err != nil {
		return nil, err
	}

	var payload any
	switch tag {
	case tagRegisterAgentRequest:
		var m RegisterAgentRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagRegisterAgentResponse:
		var m RegisterAgentResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagUnregisterAgentRequest:
		var m UnregisterAgentRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagUnregisterAgentResponse:
		var m UnregisterAgentResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateJobRequest:
		var m CreateJobRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateJobResponse:
		var m CreateJobResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCancelJobRequest:
		var m CancelJobRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCancelJobResponse:
		var m CancelJobResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagJobInputRequest:
		var m JobInputRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagJobInputResponse:
		var m JobInputResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagJobOutputRequest:
		var m JobOutputRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagJobOutputResponse:
		var m JobOutputResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagRegisterAdapterRequest:
		var m RegisterAdapterRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagRegisterAdapterResponse:
		var m RegisterAdapterResponse
		err = m.UnmarshalCbor(r)
		payload = m
	case tagUnregisterAdapterRequest:
		var m UnregisterAdapterRequest
		err = m.UnmarshalCbor(r)
		payload = m
	case tagUnregisterAdapterResponse:
		var m UnregisterAdapterResponse
		err = m.UnmarshalCbor(r)
		payload = m
	default:
		return nil, ErrUnknownTag
	}
	if err != nil {
		return nil, err
	}

	if r.Len() != 0 {
		return nil, errors.New("unexpected trailing bytes")
	}

	return payload, nil
}

// RegisterAgentSubject returns the NATS subject for registering an agent with the gateway.
func RegisterAgentSubject(gatewayID string) string {
	return "FJ.GATEWAY." + gatewayID + ".RPC.AGENT.REGISTER"
}

// RegisterAdapterSubject returns the NATS subject for registering an adapter with the gateway.
func RegisterAdapterSubject(gatewayID string) string {
	return "FJ.GATEWAY." + gatewayID + ".RPC.ADAPTER.REGISTER"
}

// UnregisterAdapterSubject returns the NATS subject for unregistering an adapter from the gateway.
func UnregisterAdapterSubject(gatewayID string) string {
	return "FJ.GATEWAY." + gatewayID + ".RPC.ADAPTER.UNREGISTER"
}

// UnregisterAgentSubject returns the NATS subject for unregistering an agent from the gateway.
func UnregisterAgentSubject(gatewayID string) string {
	return "FJ.GATEWAY." + gatewayID + ".RPC.AGENT.UNREGISTER"
}

// CreateJobSubject returns the NATS subject for creating a job on the gateway.
func CreateJobSubject(gatewayID string) string {
	return "FJ.GATEWAY." + gatewayID + ".RPC.JOB.CREATE"
}

// CancelJobSubject returns the NATS subject for cancelling a job on the gateway.
func CancelJobSubject(gatewayID string) string {
	return "FJ.GATEWAY." + gatewayID + ".RPC.JOB.CANCEL"
}

// JobInputSubject returns the NATS subject for passing input to a job.
func JobInputSubject(gatewayID string) string {
	return "FJ.GATEWAY." + gatewayID + ".RPC.JOB.INPUT"
}

// JobOutputSubject returns the NATS subject for reading a job's output.
func JobOutputSubject(gatewayID string) string {
	return "FJ.GATEWAY." + gatewayID + ".RPC.JOB.OUTPUT"
}

// writeStringSlice writes a slice of strings as a definite-length CBOR array.
func writeStringSlice(ss []string, w io.Writer) error {
	err := cboring.WriteArrayLength(uint64(len(ss)), w)
	if err != nil {
		return err
	}

	for _, s := range ss {
		err := cboring.WriteTextString(s, w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readStringSlice reads a definite-length CBOR array of strings. An empty
// array is decoded as a nil slice.
func readStringSlice(r io.Reader) ([]string, error) {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	ss := make([]string, l)
	for i := range ss {
		s, err := cboring.ReadTextString(r)
		if err != nil {
			return nil, err
		}
		ss[i] = s
	}

	return ss, nil
}

// writeStringMap writes a map of strings as a definite-length CBOR map. Keys
// are written in sorted order for deterministic output.
func writeStringMap(m map[string]string, w io.Writer) error {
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
		err = cboring.WriteTextString(m[k], w)
		if err != nil {
			return err
		}
	}

	return nil
}

// readStringMap reads a definite-length CBOR map of strings. An empty map is
// decoded as a nil map.
func readStringMap(r io.Reader) (map[string]string, error) {
	l, err := cboring.ReadMapPairLength(r)
	if err != nil {
		return nil, err
	}

	if l == 0 {
		return nil, nil
	}

	m := make(map[string]string, l)
	for range l {
		k, err := cboring.ReadTextString(r)
		if err != nil {
			return nil, err
		}

		v, err := cboring.ReadTextString(r)
		if err != nil {
			return nil, err
		}

		m[k] = v
	}

	return m, nil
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

// writeError writes an error as a CBOR text string. A nil error is encoded as
// an empty string.
func writeError(e error, w io.Writer) error {
	var msg string
	if e != nil {
		msg = e.Error()
	}
	return cboring.WriteTextString(msg, w)
}

// readError reads an error from a CBOR text string. An empty string is decoded
// as a nil error.
func readError(r io.Reader) (error, error) {
	msg, err := cboring.ReadTextString(r)
	if err != nil {
		return nil, err
	}

	if msg == "" {
		return nil, nil
	}

	return errors.New(msg), nil
}
