package blockstore

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/cockroachdb/pebble"
	"github.com/mingwe-chain/mingwe/block"
)

var (
	ErrBlockNotFound = errors.New("block not found")
	ErrAlreadyExists = errors.New("block height already exists")
	ErrInvalidOrder  = errors.New("invalid block order")
	ErrInvalidBlock  = errors.New("invalid block")
)

var (
	latestHeightKey = []byte("meta:latest_height")
)

type Store struct {
	db *pebble.DB
}

func Open(path string) (*Store, error) {
	db, err := pebble.Open(path, &pebble.Options{})
	if err != nil {
		return nil, fmt.Errorf("open block database: %w", err)
	}

	return &Store{db: db}, nil
}

func blockKey(height uint64) []byte {
	key := make([]byte, 9)
	key[0] = 'b'
	binary.BigEndian.PutUint64(key[1:], height)
	return key
}

func encodeHeight(height uint64) []byte {
	data := make([]byte, 8)
	binary.BigEndian.PutUint64(data, height)
	return data
}

func decodeHeight(data []byte) (uint64, error) {
	if len(data) != 8 {
		return 0, errors.New("invalid stored height")
	}
	return binary.BigEndian.Uint64(data), nil
}

// LatestHeight returns the latest stored block height.
// The boolean is false when the store is empty.
func (s *Store) LatestHeight() (uint64, bool, error) {
	value, closer, err := s.db.Get(latestHeightKey)
	if err != nil {
		if errors.Is(err, pebble.ErrNotFound) {
			return 0, false, nil
		}
		return 0, false, err
	}
	defer closer.Close()

	height, err := decodeHeight(value)
	if err != nil {
		return 0, false, err
	}

	return height, true, nil
}

// GetBlock retrieves a block by height.
func (s *Store) GetBlock(height uint64) (*block.Block, error) {
	value, closer, err := s.db.Get(blockKey(height))
	if err != nil {
		if errors.Is(err, pebble.ErrNotFound) {
			return nil, ErrBlockNotFound
		}
		return nil, err
	}
	defer closer.Close()

	var result block.Block
	if err := json.Unmarshal(value, &result); err != nil {
		return nil, fmt.Errorf("decode block: %w", err)
	}

	return &result, nil
}

// Append stores a block permanently.
// Blocks must be appended sequentially and cannot be overwritten.
func (s *Store) Append(b *block.Block) error {
	if b == nil {
		return ErrInvalidBlock
	}

	if err := b.Validate(); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidBlock, err)
	}

	latest, exists, err := s.LatestHeight()
	if err != nil {
		return err
	}

	if !exists {
		if b.Header.Height != 0 || b.Header.PreviousHash != "" {
			return ErrInvalidOrder
		}
	} else {
		if latest == ^uint64(0) {
			return ErrInvalidOrder
		}

		if b.Header.Height != latest+1 {
			return ErrInvalidOrder
		}

		previous, err := s.GetBlock(latest)
		if err != nil {
			return err
		}

		if b.Header.PreviousHash != previous.Hash {
			return ErrInvalidOrder
		}
	}

	encoded, err := json.Marshal(b)
	if err != nil {
		return err
	}

	batch := s.db.NewBatch()
	defer batch.Close()

	if err := batch.Set(blockKey(b.Header.Height), encoded, nil); err != nil {
		return err
	}

	if err := batch.Set(
		latestHeightKey,
		encodeHeight(b.Header.Height),
		nil,
	); err != nil {
		return err
	}

	return s.db.Apply(batch, pebble.Sync)
}

func (s *Store) Close() error {
	return s.db.Close()
}
