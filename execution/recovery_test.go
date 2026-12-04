package execution

import (
	"crypto/ed25519"
	"crypto/rand"
	"path/filepath"
	"testing"

	"github.com/mingwe-chain/mingwe/chain"
	"github.com/mingwe-chain/mingwe/state"
	"github.com/mingwe-chain/mingwe/transaction"
)

// Simulates the crash window after the block database durably commits a block
// but before the state ledger applies it. Reopening both DBs and replaying the
// stored block must converge state exactly once.
func TestRecoverCommittedBlockAfterInterruptedStateApply(t *testing.T) {
	dir := t.TempDir()
	chainPath := filepath.Join(dir, "chain")
	statePath := filepath.Join(dir, "state")

	c, err := chain.Open(chainPath)
	if err != nil {
		t.Fatal(err)
	}
	genesis, err := c.InitializeGenesis(1)
	if err != nil {
		t.Fatal(err)
	}

	l, err := state.OpenLedger(statePath)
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
	if err := l.ApplyGenesisAllocations(map[string]uint64{from: 1000}, "recovery-genesis-config"); err != nil {
		t.Fatal(err)
	}
	if err := l.InitializeAppliedGenesis(genesis.Hash); err != nil {
		t.Fatal(err)
	}

	tx := transaction.Transaction{ChainID: "recovery-chain", To: to, Amount: 100, Nonce: 0, GasLimit: 21000, Fee: 5}
	if err := tx.Sign(priv); err != nil {
		t.Fatal(err)
	}
	candidate, err := c.NextBlock([]transaction.Transaction{tx}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.CommitBlock(candidate); err != nil {
		t.Fatal(err)
	}

	// Crash boundary: intentionally close without calling Executor.ApplyBlock.
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}

	c, err = chain.Open(chainPath)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	l, err = state.OpenLedger(statePath)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	stored, err := c.GetBlock(1)
	if err != nil {
		t.Fatal(err)
	}
	exec, err := NewExecutor("recovery-chain", l)
	if err != nil {
		t.Fatal(err)
	}
	if err := exec.ApplyBlock(stored); err != nil {
		t.Fatalf("recovery apply failed: %v", err)
	}
	// Recovery replay a second time must be harmless.
	if err := exec.ApplyBlock(stored); err != nil {
		t.Fatalf("idempotent replay failed: %v", err)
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
	height, hash, initialized, err := l.AppliedBlock()
	if err != nil {
		t.Fatal(err)
	}
	latest, err := c.LatestBlock()
	if err != nil {
		t.Fatal(err)
	}
	if sender.Balance != 895 || sender.Nonce != 1 {
		t.Fatalf("sender after recovery = %+v", sender)
	}
	if recipient.Balance != 100 || recipient.Nonce != 0 {
		t.Fatalf("recipient after recovery = %+v", recipient)
	}
	if fees != 5 {
		t.Fatalf("fee pool after recovery = %d", fees)
	}
	if !initialized || height != 1 || hash != stored.Hash || latest.Hash != stored.Hash {
		t.Fatalf("recovered chain/state marker mismatch: state height=%d hash=%s, chain hash=%s", height, hash, latest.Hash)
	}
}
