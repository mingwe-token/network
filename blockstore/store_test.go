package blockstore

import (
	"errors"
	"testing"

	"github.com/mingwe-chain/mingwe/block"
)

func makeTestBlock(
	height uint64,
	previousHash string,
	timestamp int64,
) *block.Block {
	b := &block.Block{
		Header: block.Header{
			Height:       height,
			PreviousHash: previousHash,
			Timestamp:    timestamp,
		},
	}

	hash, _ := b.CalculateHash()
	b.Hash = hash

	return b
}

func TestAppendAndReadBlocks(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	genesis := makeTestBlock(0, "", 1000)

	if err := store.Append(genesis); err != nil {
		t.Fatal(err)
	}

	second := makeTestBlock(1, genesis.Hash, 2000)

	if err := store.Append(second); err != nil {
		t.Fatal(err)
	}

	got, err := store.GetBlock(1)
	if err != nil {
		t.Fatal(err)
	}

	if got.Hash != second.Hash {
		t.Fatal("stored block hash does not match")
	}

	height, exists, err := store.LatestHeight()
	if err != nil {
		t.Fatal(err)
	}

	if !exists || height != 1 {
		t.Fatalf("latest height = %d, exists = %v", height, exists)
	}
}

func TestBlockCannotBeOverwritten(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	genesis := makeTestBlock(0, "", 1000)

	if err := store.Append(genesis); err != nil {
		t.Fatal(err)
	}

	err = store.Append(genesis)
	if !errors.Is(err, ErrInvalidOrder) {
		t.Fatalf("expected ErrInvalidOrder, got %v", err)
	}
}

func TestInvalidPreviousHashRejected(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	genesis := makeTestBlock(0, "", 1000)

	if err := store.Append(genesis); err != nil {
		t.Fatal(err)
	}

	badBlock := makeTestBlock(
		1,
		"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		2000,
	)

	err = store.Append(badBlock)
	if !errors.Is(err, ErrInvalidOrder) {
		t.Fatalf("expected ErrInvalidOrder, got %v", err)
	}
}
