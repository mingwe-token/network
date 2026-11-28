package state

import (
	"testing"

	"github.com/mingwe-token/network/internal/storage"
)

func TestTransfer(t *testing.T) {
	db, err := storage.Open(t.TempDir() + "/node.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	s := New(db)

	from := "mingwe1sender"
	to := "mingwe1receiver"

	if err := s.SetBalance(from, 1000); err != nil {
		t.Fatal(err)
	}
	if err := s.SetBalance(to, 200); err != nil {
		t.Fatal(err)
	}
	if err := s.SetNonce(from, 0); err != nil {
		t.Fatal(err)
	}

	if err := s.Transfer(from, to, 300, 0); err != nil {
		t.Fatalf("transfer failed: %v", err)
	}

	fromBalance, err := s.GetBalance(from)
	if err != nil {
		t.Fatal(err)
	}
	toBalance, err := s.GetBalance(to)
	if err != nil {
		t.Fatal(err)
	}
	nonce, err := s.GetNonce(from)
	if err != nil {
		t.Fatal(err)
	}

	if fromBalance != 700 {
		t.Errorf("sender balance = %d, want 700", fromBalance)
	}
	if toBalance != 500 {
		t.Errorf("recipient balance = %d, want 500", toBalance)
	}
	if nonce != 1 {
		t.Errorf("nonce = %d, want 1", nonce)
	}

	if err := s.Transfer(from, to, 100, 0); err == nil {
		t.Error("expected invalid nonce error")
	}

	if err := s.Transfer(from, to, 10000, 1); err == nil {
		t.Error("expected insufficient balance error")
	}
}
