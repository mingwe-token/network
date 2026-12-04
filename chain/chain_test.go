package chain

import (
	"errors"
	"testing"

	"github.com/mingwe-chain/mingwe/transaction"
)

func TestGenesisAndBlockPersistence(t *testing.T) {
	dbPath := t.TempDir()

	c, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}

	genesis, err := c.InitializeGenesis(1000)
	if err != nil {
		t.Fatal(err)
	}

	if genesis.Header.Height != 0 {
		t.Fatalf("genesis height = %d, want 0", genesis.Header.Height)
	}

	candidate, err := c.NextBlock(
		[]transaction.Transaction{},
		2000,
	)
	if err != nil {
		t.Fatal(err)
	}

	if candidate.Header.Height != 1 {
		t.Fatalf("candidate height = %d, want 1", candidate.Header.Height)
	}

	if candidate.Header.PreviousHash != genesis.Hash {
		t.Fatal("candidate previous hash does not match genesis")
	}

	if err := c.CommitBlock(candidate); err != nil {
		t.Fatal(err)
	}

	latest, err := c.LatestBlock()
	if err != nil {
		t.Fatal(err)
	}

	if latest.Hash != candidate.Hash {
		t.Fatal("latest block hash mismatch")
	}

	if err := c.Close(); err != nil {
		t.Fatal(err)
	}

	// Reopen the database to verify persistence.
	c, err = Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	latest, err = c.LatestBlock()
	if err != nil {
		t.Fatal(err)
	}

	if latest.Header.Height != 1 {
		t.Fatalf("reopened height = %d, want 1", latest.Header.Height)
	}

	if latest.Hash != candidate.Hash {
		t.Fatal("block hash changed after reopening")
	}
}

func TestGenesisCannotBeInitializedTwice(t *testing.T) {
	c, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if _, err := c.InitializeGenesis(1000); err != nil {
		t.Fatal(err)
	}

	_, err = c.InitializeGenesis(2000)
	if !errors.Is(err, ErrGenesisExists) {
		t.Fatalf("expected ErrGenesisExists, got %v", err)
	}
}

func TestCommitRejectsWrongHeight(t *testing.T) {
	c, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	genesis, err := c.InitializeGenesis(1000)
	if err != nil {
		t.Fatal(err)
	}

	candidate, err := c.NextBlock(nil, 2000)
	if err != nil {
		t.Fatal(err)
	}

	candidate.Header.Height = 5
	candidate.Hash, err = candidate.CalculateHash()
	if err != nil {
		t.Fatal(err)
	}

	err = c.CommitBlock(candidate)
	if !errors.Is(err, ErrInvalidNext) {
		t.Fatalf("expected ErrInvalidNext, got %v", err)
	}

	latest, err := c.LatestBlock()
	if err != nil {
		t.Fatal(err)
	}

	if latest.Hash != genesis.Hash {
		t.Fatal("chain changed after rejected block")
	}
}
