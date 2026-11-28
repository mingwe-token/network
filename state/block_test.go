package state

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"path/filepath"
	"testing"

	"github.com/mingwe-chain/mingwe/transaction"
)

func TestBlockStateApplyIsAtomicAndIdempotent(t *testing.T) {
	ledger, err := OpenLedger(filepath.Join(t.TempDir(), "ledger"))
	if err != nil {
		t.Fatal(err)
	}
	defer ledger.Close()

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	recipientPub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	from, to := transaction.Address(pub), transaction.Address(recipientPub)
	if err := ledger.ApplyGenesisAllocations(map[string]uint64{from: 1000}, "test-genesis"); err != nil {
		t.Fatal(err)
	}
	genesisHash := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if err := ledger.InitializeAppliedGenesis(genesisHash); err != nil {
		t.Fatal(err)
	}

	tx := transaction.Transaction{ChainID: "test-chain", To: to, Amount: 100, Nonce: 0, GasLimit: 21000, Fee: 5}
	if err := tx.Sign(priv); err != nil {
		t.Fatal(err)
	}
	blockHash := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	txs := []transaction.Transaction{tx}
	if err := ledger.ValidateBlockTransactions(1, blockHash, "test-chain", txs); err != nil {
		t.Fatal(err)
	}
	// Preflight must not mutate balances.
	account, err := ledger.GetAccount(from)
	if err != nil {
		t.Fatal(err)
	}
	if account.Balance != 1000 || account.Nonce != 0 {
		t.Fatalf("preflight changed state: %+v", account)
	}

	if err := ledger.ApplyBlockTransactions(1, blockHash, "test-chain", txs); err != nil {
		t.Fatal(err)
	}
	// Replaying the exact committed block is a no-op.
	if err := ledger.ApplyBlockTransactions(1, blockHash, "test-chain", txs); err != nil {
		t.Fatal(err)
	}

	sender, err := ledger.GetAccount(from)
	if err != nil {
		t.Fatal(err)
	}
	recipient, err := ledger.GetAccount(to)
	if err != nil {
		t.Fatal(err)
	}
	fees, err := ledger.FeePool()
	if err != nil {
		t.Fatal(err)
	}
	if sender.Balance != 895 || sender.Nonce != 1 {
		t.Fatalf("sender: %+v", sender)
	}
	if recipient.Balance != 100 {
		t.Fatalf("recipient: %+v", recipient)
	}
	if fees != 5 {
		t.Fatalf("fee pool = %d, want 5", fees)
	}
	height, hash, ok, err := ledger.AppliedBlock()
	if err != nil {
		t.Fatal(err)
	}
	if !ok || height != 1 || hash != blockHash {
		t.Fatalf("applied marker: height=%d hash=%s ok=%v", height, hash, ok)
	}
}

func TestOldNonceRejectedInNextBlockWithoutStateChange(t *testing.T) {
	ledger, err := OpenLedger(filepath.Join(t.TempDir(), "ledger"))
	if err != nil {
		t.Fatal(err)
	}
	defer ledger.Close()

	senderPub, senderPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	recipientPub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	from := transaction.Address(senderPub)
	to := transaction.Address(recipientPub)

	if err := ledger.ApplyGenesisAllocations(map[string]uint64{from: 1000}, "nonce-replay-genesis"); err != nil {
		t.Fatal(err)
	}
	genesisHash := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if err := ledger.InitializeAppliedGenesis(genesisHash); err != nil {
		t.Fatal(err)
	}

	tx := transaction.Transaction{
		ChainID:  "test-chain",
		To:       to,
		Amount:   100,
		Nonce:    0,
		GasLimit: 21000,
		Fee:      5,
	}
	if err := tx.Sign(senderPriv); err != nil {
		t.Fatal(err)
	}

	block1Hash := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	if err := ledger.ApplyBlockTransactions(1, block1Hash, "test-chain", []transaction.Transaction{tx}); err != nil {
		t.Fatalf("first transaction should succeed: %v", err)
	}

	// Attempt to replay the same signed transaction in a new block.
	block2Hash := "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
	err = ledger.ValidateBlockTransactions(2, block2Hash, "test-chain", []transaction.Transaction{tx})
	if !errors.Is(err, ErrInvalidNonce) {
		t.Fatalf("replayed old nonce validation error = %v, want %v", err, ErrInvalidNonce)
	}

	err = ledger.ApplyBlockTransactions(2, block2Hash, "test-chain", []transaction.Transaction{tx})
	if !errors.Is(err, ErrInvalidNonce) {
		t.Fatalf("replayed old nonce apply error = %v, want %v", err, ErrInvalidNonce)
	}

	sender, err := ledger.GetAccount(from)
	if err != nil {
		t.Fatal(err)
	}
	recipient, err := ledger.GetAccount(to)
	if err != nil {
		t.Fatal(err)
	}
	fees, err := ledger.FeePool()
	if err != nil {
		t.Fatal(err)
	}
	height, hash, initialized, err := ledger.AppliedBlock()
	if err != nil {
		t.Fatal(err)
	}

	if sender.Balance != 895 || sender.Nonce != 1 {
		t.Fatalf("sender changed after rejected replay: %+v", sender)
	}
	if recipient.Balance != 100 || recipient.Nonce != 0 {
		t.Fatalf("recipient changed after rejected replay: %+v", recipient)
	}
	if fees != 5 {
		t.Fatalf("fee pool after rejected replay = %d, want 5", fees)
	}
	if !initialized || height != 1 || hash != block1Hash {
		t.Fatalf("applied marker after rejected replay: initialized=%v height=%d hash=%s", initialized, height, hash)
	}
}
