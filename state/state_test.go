package state

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestPersistentTransfer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger")

	ledger, err := OpenLedger(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := ledger.SetBalance("alice", 1000); err != nil {
		t.Fatal(err)
	}

	if err := ledger.SetBalance("bob", 0); err != nil {
		t.Fatal(err)
	}

	if err := ledger.Transfer("alice", "bob", 300, 0); err != nil {
		t.Fatal(err)
	}

	if err := ledger.Close(); err != nil {
		t.Fatal(err)
	}

	// Reopen database: balances must survive restart.
	ledger, err = OpenLedger(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ledger.Close()

	alice, err := ledger.GetAccount("alice")
	if err != nil {
		t.Fatal(err)
	}

	bob, err := ledger.GetAccount("bob")
	if err != nil {
		t.Fatal(err)
	}

	if alice.Balance != 700 || alice.Nonce != 1 {
		t.Fatalf("unexpected alice account: %+v", alice)
	}

	if bob.Balance != 300 {
		t.Fatalf("unexpected bob account: %+v", bob)
	}
}

func TestInsufficientBalance(t *testing.T) {
	ledger, err := OpenLedger(filepath.Join(t.TempDir(), "ledger"))
	if err != nil {
		t.Fatal(err)
	}
	defer ledger.Close()

	if err := ledger.SetBalance("alice", 100); err != nil {
		t.Fatal(err)
	}

	err = ledger.Transfer("alice", "bob", 200, 0)
	if !errors.Is(err, ErrInsufficient) {
		t.Fatalf("expected insufficient balance, got: %v", err)
	}
}
