package block

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/mingwe-chain/mingwe/internal/storage"
)

type Store struct {
	db *storage.DB
}

func NewStore(db *storage.DB) *Store {
	return &Store{db: db}
}

func blockKey(height uint64) string {
	return fmt.Sprintf("block/height/%020d", height)
}

func StorageEntries(b Block) ([]storage.Entry, error) {
	data, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}

	hash := b.Hash()

	return []storage.Entry{
		{
			Key:   []byte(blockKey(b.Header.Height)),
			Value: data,
		},
		{
			Key:   []byte("chain/last_height"),
			Value: []byte(strconv.FormatUint(b.Header.Height, 10)),
		},
		{
			Key:   []byte("chain/last_hash"),
			Value: hash[:],
		},
	}, nil
}

func (s *Store) SaveBlock(b Block) error {
	entries, err := StorageEntries(b)
	if err != nil {
		return err
	}

	return s.db.SetBatch(entries)
}

func (s *Store) GetBlock(height uint64) (*Block, error) {
	data, err := s.db.Get([]byte(blockKey(height)))
	if err != nil {
		return nil, err
	}

	var b Block
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}

	return &b, nil
}

func (s *Store) LastHeight() (uint64, error) {
	data, err := s.db.Get([]byte("chain/last_height"))
	if err != nil {
		return 0, err
	}

	return strconv.ParseUint(string(data), 10, 64)
}

func (s *Store) LastHash() ([]byte, error) {
	return s.db.Get([]byte("chain/last_hash"))
}
