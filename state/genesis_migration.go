package state

import (
	"errors"
	"fmt"
	"math"

	"github.com/cockroachdb/pebble"
)

// MigrateGenesisMetadata performs a narrowly guarded one-time migration for the
// known legacy genesis marker. It preserves account balances, nonces, fees,
// and applied-block metadata. All metadata changes are committed atomically.
func (l *Ledger) MigrateGenesisMetadata(
	oldHash, newHash string,
	fixedSupply uint64,
	expectedAppliedHeight uint64,
	expectedAppliedHash string,
	expectedAccountTotal uint64,
	expectedFeePool uint64,
) error {
	if len(oldHash) != 64 || len(newHash) != 64 ||
		fixedSupply == 0 || expectedAppliedHash == "" {
		return errors.New("invalid migration parameters")
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	marker, markerCloser, err := l.db.Get([]byte("meta:genesis_config_hash"))
	if err != nil {
		return fmt.Errorf("read existing genesis marker: %w", err)
	}
	storedMarker := string(append([]byte(nil), marker...))
	_ = markerCloser.Close()
	if storedMarker != oldHash {
		return fmt.Errorf("migration refused: old genesis marker mismatch (got %s)", storedMarker)
	}

	if _, closer, err := l.db.Get([]byte(fixedSupplyKey)); err == nil {
		_ = closer.Close()
		return errors.New("migration refused: fixed supply metadata already exists")
	} else if !errors.Is(err, pebble.ErrNotFound) {
		return fmt.Errorf("check fixed supply metadata: %w", err)
	}

	height, hash, initialized, err := l.appliedBlockLocked()
	if err != nil {
		return fmt.Errorf("read applied block marker: %w", err)
	}
	if !initialized || height != expectedAppliedHeight || hash != expectedAppliedHash {
		return fmt.Errorf("migration refused: applied block marker differs (initialized=%v height=%d hash=%s)", initialized, height, hash)
	}

	accountTotal, err := l.accountBalanceTotalLocked()
	if err != nil {
		return fmt.Errorf("sum account balances: %w", err)
	}
	fees, err := l.feePoolLocked()
	if err != nil {
		return fmt.Errorf("read fee pool: %w", err)
	}
	if accountTotal != expectedAccountTotal || fees != expectedFeePool {
		return fmt.Errorf("migration refused: state totals differ (accounts=%d fees=%d)", accountTotal, fees)
	}
	if accountTotal > math.MaxUint64-fees || accountTotal+fees > fixedSupply {
		return errors.New("migration refused: account balances plus fees exceed configured supply")
	}

	reserve := fixedSupply - accountTotal - fees
	batch := l.db.NewBatch()
	defer batch.Close()

	if err := batch.Set([]byte(fixedSupplyKey), mustJSONUint(fixedSupply), nil); err != nil {
		return err
	}
	if err := batch.Set([]byte(unallocatedKey), mustJSONUint(reserve), nil); err != nil {
		return err
	}
	if err := batch.Set([]byte("meta:genesis_config_hash"), []byte(newHash), nil); err != nil {
		return err
	}
	if err := l.db.Apply(batch, pebble.Sync); err != nil {
		return err
	}
	return l.auditSupplyLockedError()
}
