package directory

import (
	"context"
	"strings"

	"github.com/nats-io/nats.go/jetstream"
)

const idKeyPrefix = "id."

const (
	adapterDirectoryName   = "adapters"
	agentDirectoryName     = "agents"
	agentHostDirectoryName = "agent-hosts"
	gatewayDirectoryName   = "gateways"
	jobsDirectoryName      = "jobs"
	roleDirectoryName      = "roles"
	userDirectoryName      = "users"
)

func formatKey(parts ...string) string {
	return strings.Join(parts, ".")
}

// ValidateKey returns ErrNameInvalid if key is not a legal NATS KV key:
// non-empty, no leading or trailing '.', charset [-/_=.A-Za-z0-9].
func ValidateKey(key string) error {
	if len(key) == 0 || key[0] == '.' || key[len(key)-1] == '.' {
		return ErrNameInvalid
	}
	for i := 0; i < len(key); i++ {
		if !validKeyChar(key[i]) {
			return ErrNameInvalid
		}
	}
	return nil
}

func validKeyChar(c byte) bool {
	return c == '-' || c == '/' || c == '_' || c == '=' || c == '.' ||
		(c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

type Directory struct {
	store jetstream.KeyValue
}

func Open(ctx context.Context, js jetstream.JetStream, name string) (Directory, error) {
	store, err := js.CreateKeyValue(ctx, jetstream.KeyValueConfig{
		Bucket: name,
	})
	if err != nil {
		return Directory{}, translate(err)
	}
	return Directory{
		store: store,
	}, nil
}

func (d *Directory) Create(ctx context.Context, id string, value []byte, keys ...string) (revision uint64, err error) {
	id = idKeyPrefix + strings.ToLower(id)
	revision, err = d.store.Create(ctx, id, value)
	if err != nil {
		return 0, translate(err)
	}

	created := make([]string, 0, len(keys))
	defer func() {
		if err == nil {
			return
		}
		_ = d.store.Delete(ctx, id)
		for _, k := range created {
			_ = d.store.Delete(ctx, k)
		}
	}()

	for _, key := range keys {
		key = strings.ToLower(key)
		_, err = d.store.Create(ctx, key, []byte(id))
		if err != nil {
			return 0, translate(err)
		}
		created = append(created, key)
	}

	return revision, nil
}

func (d *Directory) Update(ctx context.Context, id string, value []byte, revision uint64) (uint64, error) {
	id = idKeyPrefix + strings.ToLower(id)
	revision, err := d.store.Update(ctx, id, value, revision)
	if err != nil {
		return 0, translate(err)
	}

	return revision, nil
}

func (d *Directory) Delete(ctx context.Context, id string, keys ...string) error {
	id = idKeyPrefix + strings.ToLower(id)
	err := d.store.Purge(ctx, id)
	if err != nil {
		return translate(err)
	}

	for _, key := range keys {
		key = strings.ToLower(key)
		err := d.store.Purge(ctx, key)
		if err != nil {
			return translate(err)
		}
	}

	return nil
}

func (d *Directory) Get(ctx context.Context, key string) (DirectoryEntry, error) {
	key = strings.ToLower(key)

	// Try as a direct id key first.
	v, err := d.store.Get(ctx, idKeyPrefix+key)
	if err == nil {
		return DirectoryEntry{
			Value:    v.Value(),
			Revision: v.Revision(),
		}, nil
	}

	// Try as a reference key.
	v, err = d.store.Get(ctx, key)
	if err != nil {
		return DirectoryEntry{}, translate(err)
	}

	// Resolve reference to id value.
	v2, err := d.store.Get(ctx, string(v.Value()))
	if err != nil {
		return DirectoryEntry{}, translate(err)
	}

	return DirectoryEntry{
		Value:    v2.Value(),
		Revision: v2.Revision(),
	}, nil
}

func (d *Directory) List(ctx context.Context, key string) ([]DirectoryEntry, error) {
	list, err := d.store.ListKeysFiltered(ctx, idKeyPrefix+strings.ToLower(key))
	if err != nil {
		return nil, translate(err)
	}
	defer func() {
		_ = list.Stop()
	}()

	seen := make(map[string]struct{})
	for key := range list.Keys() {
		seen[key] = struct{}{}
	}

	result := make([]DirectoryEntry, 0, len(seen))
	for key := range seen {
		v, err := d.store.Get(ctx, key)
		if err != nil {
			return nil, translate(err)
		}

		result = append(result, DirectoryEntry{
			Value:    v.Value(),
			Revision: v.Revision(),
		})
	}

	return result, nil
}

type DirectoryEntry struct {
	Value    []byte
	Revision uint64
}

// EntryRef identifies another directory entry.
type EntryRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
