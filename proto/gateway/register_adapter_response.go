package gateway

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// RegisterAdapterResponse is a response to a RegisterAdapterRequest. Config
// holds the gateway-provided part of the configuration, which is merged with
// the configuration from the request.
type RegisterAdapterResponse struct {
	Config map[string]any
	Error  error
}

// MarshalCbor encodes the response as a CBOR array: [config, error].
func (m *RegisterAdapterResponse) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(2, w)
	if err != nil {
		return err
	}

	err = writeAnyMap(m.Config, w)
	if err != nil {
		return err
	}

	return writeError(m.Error, w)
}

// UnmarshalCbor decodes the response from its CBOR representation.
func (m *RegisterAdapterResponse) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 2 {
		return errors.New("invalid message array length")
	}

	config, err := readAnyMap(r)
	if err != nil {
		return err
	}
	m.Config = config

	respErr, err := readError(r)
	if err != nil {
		return err
	}
	m.Error = respErr

	return nil
}
