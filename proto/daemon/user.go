package daemon

import (
	"errors"
	"io"

	"github.com/dtn7/cboring"
)

// User is a NATS user as returned by the daemon.
type User struct {
	ID          string
	Name        string
	Description string
	PublicKey   string
	JWT         string
	Privileges  []string
	CreatedAt   int64
	ExpiresAt   int64
}

// MarshalCbor encodes the user as a CBOR array:
// [name, id, description, publicKey, jwt, privileges, createdAt, expiresAt].
func (m *User) MarshalCbor(w io.Writer) error {
	err := cboring.WriteArrayLength(8, w)
	if err != nil {
		return err
	}

	for _, s := range []string{m.Name, m.ID, m.Description, m.PublicKey, m.JWT} {
		err := cboring.WriteTextString(s, w)
		if err != nil {
			return err
		}
	}

	err = writeStringSlice(m.Privileges, w)
	if err != nil {
		return err
	}

	for _, n := range []int64{m.CreatedAt, m.ExpiresAt} {
		err := cboring.WriteInt(n, w)
		if err != nil {
			return err
		}
	}

	return nil
}

// UnmarshalCbor decodes the user from its CBOR representation.
func (m *User) UnmarshalCbor(r io.Reader) error {
	l, err := cboring.ReadArrayLength(r)
	if err != nil {
		return err
	}
	if l != 8 {
		return errors.New("invalid message array length")
	}

	for _, f := range []*string{&m.Name, &m.ID, &m.Description, &m.PublicKey, &m.JWT} {
		s, err := cboring.ReadTextString(r)
		if err != nil {
			return err
		}
		*f = s
	}

	privileges, err := readStringSlice(r)
	if err != nil {
		return err
	}

	createdAt, err := cboring.ReadInt(r)
	if err != nil {
		return err
	}

	expiresAt, err := cboring.ReadInt(r)
	if err != nil {
		return err
	}

	m.Privileges = privileges
	m.CreatedAt = createdAt
	m.ExpiresAt = expiresAt

	return nil
}
