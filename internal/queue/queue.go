package queue

import "github.com/nutsdb/nutsdb"

type Queue struct {
	db   *nutsdb.DB
	name string
}

func New(db *nutsdb.DB, name string) *Queue {
	return &Queue{
		db:   db,
		name: name,
	}
}

func (q *Queue) Open() error {
	return q.db.Update(func(tx *nutsdb.Tx) error {
		if tx.ExistBucket(nutsdb.DataStructureList, q.name) {
			return nil
		}
		return tx.NewBucket(nutsdb.DataStructureList, q.name)
	})
}

func (q *Queue) Push(key []byte, value []byte) error {
	return q.db.Update(func(tx *nutsdb.Tx) error {
		return tx.RPush(q.name, key, value)
	})
}

func (q *Queue) Peek(key []byte, count int) ([][]byte, error) {
	var result [][]byte
	err := q.db.View(func(tx *nutsdb.Tx) error {
		v, err := tx.LRange(q.name, key, 0, count)
		if err != nil {
			return err
		}
		result = v
		return nil
	})
	return result, err
}

func (q *Queue) Discard(key []byte, count int) error {
	return q.db.Update(func(tx *nutsdb.Tx) error {
		return tx.LTrim(q.name, key, 0, count)
	})
}
