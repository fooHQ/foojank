package daemon

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// Ref identifies another object by id and name.
type Ref struct {
	ID   string
	Name string
}

// MarshalCbor encodes the reference as a CBOR array: [id, name].
func (m *Ref) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(2, w)
	if err != nil {
		return err
	}

	for _, s := range []string{m.ID, m.Name} {
		err := cboring.WriteTextString(s, w)
		if err != nil {
			return err
		}
	}

	return nil
}

// UnmarshalCbor decodes the reference from its CBOR representation.
func (m *Ref) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 2 {
		return errors.New("invalid message array length")
	}

	for _, f := range []*string{&m.ID, &m.Name} {
		s, err := cboring.ReadTextString(r)
		if err != nil {
			return err
		}
		*f = s
	}

	return nil
}
