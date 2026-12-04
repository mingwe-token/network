package state

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"path/filepath"
	"testing"

	"github.com/mingwe-chain/mingwe/transaction"
)

func newNonceTestLedger(t *testing.T, balance uint64) (*Ledger, ed25519.PublicKey, ed25519.PrivateKey, string, string) {
	t.Helper()
	l, err := OpenLedger(filepath.Join(t.TempDir(), "ledger"))
	if err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	recipientPub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	from, to := transaction.Address(pub), transaction.Address(recipientPub)
	if err := l.ApplyGenesisAllocations(map[string]uint64{from: balance}, "hardening-test-genesis"); err != nil {
		t.Fatal(err)
	}
	if err := l.InitializeAppliedGenesis("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err != nil {
		t.Fatal(err)
	}
	return l, pub, priv, from, to
}

func signedTestTx(t *testing.T, priv ed25519.PrivateKey, to string, nonce, amount, fee uint64) transaction.Transaction {
	t.Helper()
	tx := transaction.Transaction{ChainID: "test-chain", To: to, Amount: amount, Nonce: nonce, GasLimit: 21000, Fee: fee}
	if err := tx.Sign(priv); err != nil {
		t.Fatal(err)
	}
	return tx
}

func TestSequentialNoncesInOneBlock(t *testing.T) {
	l, _, priv, from, to := newNonceTestLedger(t, 2000)
	defer l.Close()
	tx0 := signedTestTx(t, priv, to, 0, 100, 5)
	tx1 := signedTestTx(t, priv, to, 1, 200, 5)
	hash := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	txs := []transaction.Transaction{tx0, tx1}
	if err := l.ValidateBlockTransactions(1, hash, "test-chain", txs); err != nil {
		t.Fatalf("valid sequential nonce block rejected: %v", err)
	}
	if err := l.ApplyBlockTransactions(1, hash, "test-chain", txs); err != nil {
		t.Fatal(err)
	}
	sender, err := l.GetAccount(from)
	if err != nil {
		t.Fatal(err)
	}
	recipient, err := l.GetAccount(to)
	if err != nil {
		t.Fatal(err)
	}
	fees, err := l.FeePool()
	if err != nil {
		t.Fatal(err)
	}
	if sender.Balance != 1690 || sender.Nonce != 2 {
		t.Fatalf("sender = %+v, want balance 1690 nonce 2", sender)
	}
	if recipient.Balance != 300 {
		t.Fatalf("recipient = %+v, want balance 300", recipient)
	}
	if fees != 10 {
		t.Fatalf("fee pool = %d, want 10", fees)
	}
	supply, err := l.AuditSupplyInvariant()
	if err != nil {
		t.Fatalf("fixed supply invariant failed after block: %v", err)
	}
	if supply.FixedSupply != 2000 || supply.AccountBalances != 1990 || supply.FeePool != 10 || supply.Unallocated != 0 {
		t.Fatalf("unexpected post-block supply snapshot: %+v", supply)
	}
}

func TestNonceJumpRejectedWithoutStateChange(t *testing.T) {
	l, _, priv, from, to := newNonceTestLedger(t, 1000)
	defer l.Close()
	tx := signedTestTx(t, priv, to, 2, 100, 5)
	hash := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	err := l.ValidateBlockTransactions(1, hash, "test-chain", []transaction.Transaction{tx})
	if !errors.Is(err, ErrInvalidNonce) {
		t.Fatalf("validation error = %v, want ErrInvalidNonce", err)
	}
	err = l.ApplyBlockTransactions(1, hash, "test-chain", []transaction.Transaction{tx})
	if !errors.Is(err, ErrInvalidNonce) {
		t.Fatalf("apply error = %v, want ErrInvalidNonce", err)
	}
	sender, err := l.GetAccount(from)
	if err != nil {
		t.Fatal(err)
	}
	recipient, err := l.GetAccount(to)
	if err != nil {
		t.Fatal(err)
	}
	fees, err := l.FeePool()
	if err != nil {
		t.Fatal(err)
	}
	height, appliedHash, initialized, err := l.AppliedBlock()
	if err != nil {
		t.Fatal(err)
	}
	if sender.Balance != 1000 || sender.Nonce != 0 {
		t.Fatalf("sender changed: %+v", sender)
	}
	if recipient.Balance != 0 || recipient.Nonce != 0 {
		t.Fatalf("recipient changed: %+v", recipient)
	}
	if fees != 0 {
		t.Fatalf("fee pool changed: %d", fees)
	}
	if !initialized || height != 0 || appliedHash != "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Fatalf("applied marker changed: %d %s %v", height, appliedHash, initialized)
	}
}

func TestMultiTransactionBlockFailureIsAtomic(t *testing.T) {
	l, _, priv, from, to := newNonceTestLedger(t, 150)
	defer l.Close()
	// First tx is individually affordable (105 total); second tx makes the
	// block unaffordable. No partial first-tx state may be committed.
	tx0 := signedTestTx(t, priv, to, 0, 100, 5)
	tx1 := signedTestTx(t, priv, to, 1, 100, 5)
	hash := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	err := l.ApplyBlockTransactions(1, hash, "test-chain", []transaction.Transaction{tx0, tx1})
	if !errors.Is(err, ErrInsufficient) {
		t.Fatalf("block should fail for insufficient balance, got %v", err)
	}
	sender, err := l.GetAccount(from)
	if err != nil {
		t.Fatal(err)
	}
	recipient, err := l.GetAccount(to)
	if err != nil {
		t.Fatal(err)
	}
	fees, err := l.FeePool()
	if err != nil {
		t.Fatal(err)
	}
	height, appliedHash, initialized, err := l.AppliedBlock()
	if err != nil {
		t.Fatal(err)
	}
	if sender.Balance != 150 || sender.Nonce != 0 {
		t.Fatalf("partial sender mutation: %+v", sender)
	}
	if recipient.Balance != 0 {
		t.Fatalf("partial recipient mutation: %+v", recipient)
	}
	if fees != 0 {
		t.Fatalf("partial fee mutation: %d", fees)
	}
	if !initialized || height != 0 || appliedHash != "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Fatalf("marker advanced on failed block: %d %s %v", height, appliedHash, initialized)
	}
}
