package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/cockroachdb/pebble"
)

var (
	ErrInvalidAmount   = errors.New("amount must be greater than zero")
	ErrInsufficient    = errors.New("insufficient balance")
	ErrInvalidNonce    = errors.New("invalid nonce")
	ErrSameAccount     = errors.New("sender and recipient must differ")
	ErrOverflow        = errors.New("balance overflow")
	ErrEmptyAddress    = errors.New("address cannot be empty")
	ErrSupplyInvariant = errors.New("fixed-supply invariant violation")
	ErrSupplyLocked    = errors.New("direct balance mutation disabled after genesis")
)

type Account struct {
	Balance uint64 `json:"balance"`
	Nonce   uint64 `json:"nonce"`
}

type Ledger struct {
	db *pebble.DB
	mu sync.Mutex
}

type SupplySnapshot struct {
	FixedSupply     uint64 `json:"fixed_supply"`
	AccountBalances uint64 `json:"account_balances"`
	FeePool         uint64 `json:"fee_pool"`
	Unallocated     uint64 `json:"unallocated_reserve"`
}

const (
	fixedSupplyKey = "meta:fixed_supply"
	unallocatedKey = "meta:unallocated_reserve"
)

// OpenLedger opens or creates a persistent ledger database.
func OpenLedger(path string) (*Ledger, error) {
	db, err := pebble.Open(path, &pebble.Options{})
	if err != nil {
		return nil, fmt.Errorf("open ledger database: %w", err)
	}

	return &Ledger{db: db}, nil
}

func accountKey(address string) []byte {
	return []byte("account:" + address)
}

func (l *Ledger) GetAccount(address string) (Account, error) {
	if address == "" {
		return Account{}, ErrEmptyAddress
	}

	value, closer, err := l.db.Get(accountKey(address))
	if err != nil {
		if errors.Is(err, pebble.ErrNotFound) {
			return Account{}, nil
		}
		return Account{}, err
	}
	defer closer.Close()

	var account Account
	if err := json.Unmarshal(value, &account); err != nil {
		return Account{}, fmt.Errorf("decode account: %w", err)
	}

	return account, nil
}

func (l *Ledger) SetBalance(address string, balance uint64) error {
	if address == "" {
		return ErrEmptyAddress
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	if _, closer, err := l.db.Get([]byte(fixedSupplyKey)); err == nil {
		_ = closer.Close()
		return ErrSupplyLocked
	} else if !errors.Is(err, pebble.ErrNotFound) {
		return err
	}

	account := Account{Balance: balance}

	return l.saveAccount(address, account)
}

func (l *Ledger) saveAccount(address string, account Account) error {
	value, err := json.Marshal(account)
	if err != nil {
		return err
	}

	return l.db.Set(accountKey(address), value, pebble.Sync)
}

func (l *Ledger) Transfer(
	from string,
	to string,
	amount uint64,
	nonce uint64,
) error {
	if from == "" || to == "" {
		return ErrEmptyAddress
	}
	if amount == 0 {
		return ErrInvalidAmount
	}
	if from == to {
		return ErrSameAccount
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.auditIfInitializedLocked(); err != nil {
		return err
	}

	sender, err := l.GetAccount(from)
	if err != nil {
		return err
	}

	recipient, err := l.GetAccount(to)
	if err != nil {
		return err
	}

	if nonce != sender.Nonce {
		return ErrInvalidNonce
	}
	if sender.Balance < amount {
		return ErrInsufficient
	}
	if recipient.Balance > math.MaxUint64-amount {
		return ErrOverflow
	}
	if sender.Nonce == math.MaxUint64 {
		return ErrOverflow
	}

	sender.Balance -= amount
	sender.Nonce++

	recipient.Balance += amount

	senderData, err := json.Marshal(sender)
	if err != nil {
		return err
	}

	recipientData, err := json.Marshal(recipient)
	if err != nil {
		return err
	}

	// Both account updates are committed as one database batch.
	batch := l.db.NewBatch()
	defer batch.Close()

	if err := batch.Set(accountKey(from), senderData, nil); err != nil {
		return err
	}
	if err := batch.Set(accountKey(to), recipientData, nil); err != nil {
		return err
	}

	return l.db.Apply(batch, pebble.Sync)
}

func (l *Ledger) Close() error {
	return l.db.Close()
}

const feePoolKey = "meta:fee_pool"

// FeePool returns the total fees collected by the ledger.
func (l *Ledger) FeePool() (uint64, error) {
	value, closer, err := l.db.Get([]byte(feePoolKey))
	if err != nil {
		if errors.Is(err, pebble.ErrNotFound) {
			return 0, nil
		}
		return 0, err
	}
	defer closer.Close()

	var total uint64
	if err := json.Unmarshal(value, &total); err != nil {
		return 0, fmt.Errorf("decode fee pool: %w", err)
	}
	return total, nil
}

// ApplyTransaction atomically transfers the amount, collects the fee,
// and increments the sender nonce.
func (l *Ledger) ApplyTransaction(
	from string,
	to string,
	amount uint64,
	fee uint64,
	nonce uint64,
) error {
	if from == "" || to == "" {
		return ErrEmptyAddress
	}
	if amount == 0 {
		return ErrInvalidAmount
	}
	if fee == 0 {
		return errors.New("fee must be greater than zero")
	}
	if from == to {
		return ErrSameAccount
	}
	if amount > math.MaxUint64-fee {
		return ErrOverflow
	}

	totalCost := amount + fee

	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.auditIfInitializedLocked(); err != nil {
		return err
	}

	sender, err := l.GetAccount(from)
	if err != nil {
		return err
	}

	recipient, err := l.GetAccount(to)
	if err != nil {
		return err
	}

	if nonce != sender.Nonce {
		return ErrInvalidNonce
	}
	if sender.Balance < totalCost {
		return ErrInsufficient
	}
	if recipient.Balance > math.MaxUint64-amount {
		return ErrOverflow
	}
	if sender.Nonce == math.MaxUint64 {
		return ErrOverflow
	}

	feePool, err := l.FeePool()
	if err != nil {
		return err
	}
	if feePool > math.MaxUint64-fee {
		return ErrOverflow
	}

	sender.Balance -= totalCost
	sender.Nonce++

	recipient.Balance += amount
	feePool += fee

	senderData, err := json.Marshal(sender)
	if err != nil {
		return err
	}

	recipientData, err := json.Marshal(recipient)
	if err != nil {
		return err
	}

	feeData, err := json.Marshal(feePool)
	if err != nil {
		return err
	}

	batch := l.db.NewBatch()
	defer batch.Close()

	if err := batch.Set(accountKey(from), senderData, nil); err != nil {
		return err
	}
	if err := batch.Set(accountKey(to), recipientData, nil); err != nil {
		return err
	}
	if err := batch.Set([]byte(feePoolKey), feeData, nil); err != nil {
		return err
	}

	return l.db.Apply(batch, pebble.Sync)
}

func (l *Ledger) auditIfInitializedLocked() error {
	_, closer, err := l.db.Get([]byte(fixedSupplyKey))
	if errors.Is(err, pebble.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	_ = closer.Close()
	return l.auditSupplyLockedError()
}

// ApplyGenesisAllocations is retained for tests and legacy local tooling. Its
// fixed supply equals the sum of allocations; production genesis must call
// ApplyGenesisAllocationsWithSupply with the explicit configured supply.
func (l *Ledger) ApplyGenesisAllocations(allocations map[string]uint64, configHash string) error {
	var supply uint64
	for _, amount := range allocations {
		if amount == 0 || supply > math.MaxUint64-amount {
			return errors.New("invalid or overflowing genesis allocations")
		}
		supply += amount
	}
	return l.ApplyGenesisAllocationsWithSupply(allocations, supply, configHash)
}

// ApplyGenesisAllocationsWithSupply atomically installs balances and supply
// metadata. Unallocated genesis supply is explicitly tracked as reserve; it is
// not spendable and cannot be minted by transaction execution.
func (l *Ledger) ApplyGenesisAllocationsWithSupply(allocations map[string]uint64, fixedSupply uint64, configHash string) error {
	if configHash == "" || fixedSupply == 0 {
		return errors.New("genesis config hash and fixed supply are required")
	}
	var allocationTotal uint64
	for address, amount := range allocations {
		if address == "" || amount == 0 || allocationTotal > math.MaxUint64-amount {
			return errors.New("invalid or overflowing genesis allocation")
		}
		allocationTotal += amount
	}
	if allocationTotal > fixedSupply {
		return fmt.Errorf("genesis allocations %d exceed fixed supply %d", allocationTotal, fixedSupply)
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	const markerKey = "meta:genesis_config_hash"
	value, closer, err := l.db.Get([]byte(markerKey))
	if err == nil {
		storedHash := string(value)
		_ = closer.Close()
		if storedHash != configHash {
			return errors.New("genesis allocations already applied with a different config")
		}
		// Safe one-time metadata migration for ledgers initialized by the prior
		// prototype: current account balances + fees must fit configured supply.
		if _, supplyCloser, supplyErr := l.db.Get([]byte(fixedSupplyKey)); supplyErr == nil {
			_ = supplyCloser.Close()
			stored, readErr := l.auditSupplyLocked()
			if readErr != nil {
				return readErr
			}
			if stored.FixedSupply != fixedSupply {
				return errors.New("persisted fixed supply differs from genesis")
			}
			return nil
		} else if !errors.Is(supplyErr, pebble.ErrNotFound) {
			return supplyErr
		}
		current, err := l.accountBalanceTotalLocked()
		if err != nil {
			return err
		}
		fees, err := l.feePoolLocked()
		if err != nil {
			return err
		}
		if current > math.MaxUint64-fees || current+fees > fixedSupply {
			return fmt.Errorf("existing state exceeds configured fixed supply")
		}
		reserve := fixedSupply - current - fees
		batch := l.db.NewBatch()
		defer batch.Close()
		if err := batch.Set([]byte(fixedSupplyKey), mustJSONUint(fixedSupply), nil); err != nil {
			return err
		}
		if err := batch.Set([]byte(unallocatedKey), mustJSONUint(reserve), nil); err != nil {
			return err
		}
		if err := l.db.Apply(batch, pebble.Sync); err != nil {
			return err
		}
		return l.auditSupplyLockedError()
	} else if !errors.Is(err, pebble.ErrNotFound) {
		return err
	}

	// A fresh genesis must not silently absorb balances created by local
	// development helpers before genesis was committed.
	iter, err := l.db.NewIter(&pebble.IterOptions{})
	if err != nil {
		return err
	}
	for iter.First(); iter.Valid(); iter.Next() {
		key := string(iter.Key())
		if !strings.HasPrefix(key, "account:") {
			continue
		}
		var account Account
		if err := json.Unmarshal(iter.Value(), &account); err != nil {
			_ = iter.Close()
			return fmt.Errorf("decode pre-genesis account %q: %w", key, err)
		}
		if account.Balance != 0 || account.Nonce != 0 {
			_ = iter.Close()
			return fmt.Errorf("pre-genesis account state exists at %s", key)
		}
	}
	if err := iter.Error(); err != nil {
		_ = iter.Close()
		return err
	}
	if err := iter.Close(); err != nil {
		return err
	}

	batch := l.db.NewBatch()
	defer batch.Close()
	for address, amount := range allocations {
		account, err := l.GetAccount(address)
		if err != nil {
			return err
		}
		if account.Balance != 0 || account.Nonce != 0 {
			return fmt.Errorf("genesis allocation target %s already has state", address)
		}
		data, err := json.Marshal(Account{Balance: amount})
		if err != nil {
			return err
		}
		if err := batch.Set(accountKey(address), data, nil); err != nil {
			return err
		}
	}
	reserve := fixedSupply - allocationTotal
	if err := batch.Set([]byte(fixedSupplyKey), mustJSONUint(fixedSupply), nil); err != nil {
		return err
	}
	if err := batch.Set([]byte(unallocatedKey), mustJSONUint(reserve), nil); err != nil {
		return err
	}
	if err := batch.Set([]byte(markerKey), []byte(configHash), nil); err != nil {
		return err
	}
	if err := l.db.Apply(batch, pebble.Sync); err != nil {
		return err
	}
	return l.auditSupplyLockedError()
}

func mustJSONUint(value uint64) []byte {
	data, _ := json.Marshal(value)
	return data
}

func (l *Ledger) feePoolLocked() (uint64, error) {
	value, closer, err := l.db.Get([]byte(feePoolKey))
	if errors.Is(err, pebble.ErrNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	defer closer.Close()
	var total uint64
	if err := json.Unmarshal(value, &total); err != nil {
		return 0, fmt.Errorf("decode fee pool: %w", err)
	}
	return total, nil
}

func (l *Ledger) accountBalanceTotalLocked() (uint64, error) {
	iter, err := l.db.NewIter(&pebble.IterOptions{})
	if err != nil {
		return 0, err
	}
	defer iter.Close()
	var total uint64
	var count uint64
	for iter.First(); iter.Valid(); iter.Next() {
		key := string(iter.Key())
		if !strings.HasPrefix(key, "account:") {
			continue
		}
		count++
		var account Account
		if err := json.Unmarshal(iter.Value(), &account); err != nil {
			return 0, fmt.Errorf("decode account %q: %w", key, err)
		}
		if total > math.MaxUint64-account.Balance {
			return 0, ErrSupplyInvariant
		}
		total += account.Balance
	}
	if err := iter.Error(); err != nil {
		return 0, err
	}
	return total, nil
}

func (l *Ledger) auditSupplyLocked() (SupplySnapshot, error) {
	var snapshot SupplySnapshot
	readUint := func(key string) (uint64, error) {
		value, closer, err := l.db.Get([]byte(key))
		if err != nil {
			return 0, err
		}
		defer closer.Close()
		var n uint64
		if err := json.Unmarshal(value, &n); err != nil {
			return 0, err
		}
		return n, nil
	}
	var err error
	snapshot.FixedSupply, err = readUint(fixedSupplyKey)
	if err != nil {
		return snapshot, fmt.Errorf("fixed supply metadata missing or invalid: %w", err)
	}
	snapshot.Unallocated, err = readUint(unallocatedKey)
	if err != nil {
		return snapshot, fmt.Errorf("unallocated reserve metadata missing or invalid: %w", err)
	}
	snapshot.AccountBalances, err = l.accountBalanceTotalLocked()
	if err != nil {
		return snapshot, err
	}
	snapshot.FeePool, err = l.feePoolLocked()
	if err != nil {
		return snapshot, err
	}
	if snapshot.AccountBalances > math.MaxUint64-snapshot.FeePool || snapshot.AccountBalances+snapshot.FeePool > math.MaxUint64-snapshot.Unallocated {
		return snapshot, ErrSupplyInvariant
	}
	accounted := snapshot.AccountBalances + snapshot.FeePool + snapshot.Unallocated
	if accounted != snapshot.FixedSupply {
		return snapshot, fmt.Errorf("%w: accounts(%d) + fees(%d) + reserve(%d) != fixed supply(%d)", ErrSupplyInvariant, snapshot.AccountBalances, snapshot.FeePool, snapshot.Unallocated, snapshot.FixedSupply)
	}
	return snapshot, nil
}

// AuditSupplyInvariant checks that account balances, collected fees and the
// unallocated reserve exactly equal the immutable genesis fixed supply.
func (l *Ledger) AuditSupplyInvariant() (SupplySnapshot, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.auditSupplyLocked()
}

func (l *Ledger) auditSupplyLockedError() error {
	_, err := l.auditSupplyLocked()
	return err
}
