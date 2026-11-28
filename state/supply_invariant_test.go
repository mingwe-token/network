package state

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"path/filepath"
	"testing"

	"github.com/cockroachdb/pebble"
	"github.com/mingwe-chain/mingwe/transaction"
)

func TestFixedSupplyInvariantTracksAccountsFeesAndReserve(t *testing.T) {
	l, err := OpenLedger(filepath.Join(t.TempDir(), "ledger"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	toPub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	from, to := transaction.Address(pub), transaction.Address(toPub)
	const supply uint64 = 1_000_000
	if err := l.ApplyGenesisAllocationsWithSupply(map[string]uint64{from: 100_000}, supply, "fixed-supply-test-genesis"); err != nil {
		t.Fatal(err)
	}
	snapshot, err := l.AuditSupplyInvariant()
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.FixedSupply != supply || snapshot.AccountBalances != 100_000 || snapshot.FeePool != 0 || snapshot.Unallocated != 900_000 {
		t.Fatalf("unexpected genesis supply snapshot: %+v", snapshot)
	}
	tx := transaction.Transaction{ChainID: "test-chain", To: to, Amount: 250, Fee: 10, Nonce: 0, GasLimit: 21000}
	if err := tx.Sign(priv); err != nil {
		t.Fatal(err)
	}
	if err := l.ApplyTransaction(tx.From, tx.To, tx.Amount, tx.Fee, tx.Nonce); err != nil {
		t.Fatal(err)
	}
	snapshot, err = l.AuditSupplyInvariant()
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.AccountBalances != 99_990 || snapshot.FeePool != 10 || snapshot.Unallocated != 900_000 || snapshot.FixedSupply != supply {
		t.Fatalf("supply changed after transaction: %+v", snapshot)
	}
	if err := l.SetBalance(from, 1); !errors.Is(err, ErrSupplyLocked) {
		t.Fatalf("SetBalance after genesis = %v, want ErrSupplyLocked", err)
	}
}

func TestGenesisAllocationCannotExceedFixedSupplyAndIsAtomic(t *testing.T) {
	l, err := OpenLedger(filepath.Join(t.TempDir(), "ledger"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err := l.ApplyGenesisAllocationsWithSupply(map[string]uint64{"alice": 11}, 10, "bad-genesis"); err == nil {
		t.Fatal("expected allocations exceeding fixed supply to be rejected")
	}
	if _, _, initialized, err := l.AppliedBlock(); err != nil || initialized {
		t.Fatalf("failed genesis must not initialize applied marker: initialized=%v err=%v", initialized, err)
	}
	if err := l.ApplyGenesisAllocationsWithSupply(map[string]uint64{"alice": 10}, 10, "good-genesis"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.AuditSupplyInvariant(); err != nil {
		t.Fatal(err)
	}
}

func TestSupplyAuditDetectsOutOfBandBalanceCorruption(t *testing.T) {
	l, err := OpenLedger(filepath.Join(t.TempDir(), "ledger"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err := l.ApplyGenesisAllocationsWithSupply(map[string]uint64{"alice": 100}, 100, "corruption-test-genesis"); err != nil {
		t.Fatal(err)
	}
	if err := l.db.Set(accountKey("alice"), []byte(`{"balance":101,"nonce":0}`), pebble.Sync); err != nil {
		t.Fatal(err)
	}
	if _, err := l.AuditSupplyInvariant(); !errors.Is(err, ErrSupplyInvariant) {
		t.Fatalf("audit error = %v, want ErrSupplyInvariant", err)
	}
}
