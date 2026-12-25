// Package adapter provides functions for marshaling and unmarshaling messages
// a gateway stores for its adapters.
//
// Registration notices are queued per adapter and read with GetRegistrations.
// Job messages are queued per agent and read with GetMessages. Both are CBOR
// envelopes of [type tag, payload].
package adapter

import (
	"bytes"
	"errors"
	"io"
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
	tagRegisterAgent uint64 = iota + 1
	tagUnregisterAgent
	tagCreateJob
	tagCancelJob
	tagJobInput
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
	case RegisterAgent:
		tag, payload = tagRegisterAgent, &v
	case *RegisterAgent:
		tag, payload = tagRegisterAgent, v
	case UnregisterAgent:
		tag, payload = tagUnregisterAgent, &v
	case *UnregisterAgent:
		tag, payload = tagUnregisterAgent, v
	case CreateJob:
		tag, payload = tagCreateJob, &v
	case *CreateJob:
		tag, payload = tagCreateJob, v
	case CancelJob:
		tag, payload = tagCancelJob, &v
	case *CancelJob:
		tag, payload = tagCancelJob, v
	case JobInput:
		tag, payload = tagJobInput, &v
	case *JobInput:
		tag, payload = tagJobInput, v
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
	case tagRegisterAgent:
		var m RegisterAgent
		err = m.UnmarshalCbor(r)
		payload = m
	case tagUnregisterAgent:
		var m UnregisterAgent
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCreateJob:
		var m CreateJob
		err = m.UnmarshalCbor(r)
		payload = m
	case tagCancelJob:
		var m CancelJob
		err = m.UnmarshalCbor(r)
		payload = m
	case tagJobInput:
		var m JobInput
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
