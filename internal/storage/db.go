package storage

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/cockroachdb/pebble"
)

type DB struct {
	engine *pebble.DB
}

func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	engine, err := pebble.Open(path, &pebble.Options{})
	if err != nil {
		return nil, fmt.Errorf("open PebbleDB: %w", err)
	}

	return &DB{engine: engine}, nil
}

func (db *DB) Set(key, value []byte) error {
	return db.engine.Set(key, value, pebble.Sync)
}

func (db *DB) Get(key []byte) ([]byte, error) {
	value, closer, err := db.engine.Get(key)
	if err != nil {
		return nil, err
	}
	defer closer.Close()

	return append([]byte(nil), value...), nil
}

func (db *DB) Close() error {
	return db.engine.Close()
}

type Entry struct {
	Key   []byte
	Value []byte
}

func (db *DB) SetBatch(entries []Entry) error {
	batch := db.engine.NewBatch()
	defer batch.Close()

	for _, entry := range entries {
		if err := batch.Set(entry.Key, entry.Value, nil); err != nil {
			return err
		}
	}

	return batch.Commit(pebble.Sync)
}
