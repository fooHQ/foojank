package directory

import (
	"context"
	"encoding/json"
	"time"

	"github.com/nats-io/nats.go/jetstream"
)

type AdapterDirectory struct {
	Directory
}

func OpenAdapterDirectory(ctx context.Context, js jetstream.JetStream) (*AdapterDirectory, error) {
	dir, err := Open(ctx, js, adapterDirectoryName)
	if err != nil {
		return nil, err
	}
	return &AdapterDirectory{
		Directory: dir,
	}, nil
}

func (d *AdapterDirectory) Create(ctx context.Context, entry AdapterDirectoryEntry) (AdapterDirectoryEntry, error) {
	b, err := json.Marshal(entry)
	if err != nil {
		return AdapterDirectoryEntry{}, err
	}

	rev, err := d.Directory.Create(ctx, entry.ID, b, entry.Name)
	if err != nil {
		return AdapterDirectoryEntry{}, err
	}

	entry.Revision = rev
	return entry, nil
}

func (d *AdapterDirectory) Update(ctx context.Context, entry AdapterDirectoryEntry) (AdapterDirectoryEntry, error) {
	b, err := json.Marshal(entry)
	if err != nil {
		return AdapterDirectoryEntry{}, err
	}

	rev, err := d.Directory.Update(ctx, entry.ID, b, entry.Revision)
	if err != nil {
		return AdapterDirectoryEntry{}, err
	}

	entry.Revision = rev
	return entry, nil
}

func (d *AdapterDirectory) Get(ctx context.Context, key string) (AdapterDirectoryEntry, error) {
	v, err := d.Directory.Get(ctx, key)
	if err != nil {
		return AdapterDirectoryEntry{}, err
	}

	var entry AdapterDirectoryEntry
	err = json.Unmarshal(v.Value, &entry)
	if err != nil {
		return AdapterDirectoryEntry{}, err
	}

	entry.Revision = v.Revision

	return entry, nil
}

func (d *AdapterDirectory) List(ctx context.Context) ([]AdapterDirectoryEntry, error) {
	blobs, err := d.Directory.List(ctx, formatKey("*"))
	if err != nil {
		return nil, err
	}

	entries := make([]AdapterDirectoryEntry, 0, len(blobs))
	for _, b := range blobs {
		var entry AdapterDirectoryEntry
		err := json.Unmarshal(b.Value, &entry)
		if err != nil {
			return nil, err
		}

		entry.Revision = b.Revision
		entries = append(entries, entry)
	}

	return entries, nil
}

func (d *AdapterDirectory) Delete(ctx context.Context, adapter AdapterDirectoryEntry) error {
	return d.Directory.Delete(ctx, adapter.ID, adapter.Name)
}

type AdapterDirectoryEntry struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Gateway     EntryRef       `json:"gateway"`
	Host        string         `json:"host"`
	Port        int            `json:"port"`
	Config      map[string]any `json:"config"`
	CreatedAt   time.Time      `json:"created_at"`
	Revision    uint64         `json:"-"`
}
