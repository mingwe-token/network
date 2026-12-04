# State consistency and fixed-supply invariant

## Invariant

The ledger now records the immutable genesis `fixed_supply` and the genesis
unallocated reserve. At every successful audit:

`sum(account balances) + fee pool + unallocated reserve == fixed_supply`

Transaction amount is moved between accounts. Transaction fees move from the
sender's balance into the fee pool; they are not minted. The reserve is an
accounting remainder of genesis supply, not a spendable account and not a mint
permission.

## Enforcement

- Genesis allocation and supply metadata are written in one Pebble batch.
- Genesis allocation totals above `fixed_supply` are rejected.
- `SetBalance` is blocked once fixed-supply metadata is initialized.
- Direct transaction and block execution audit existing state before mutation.
- Block account updates, fee-pool update, and applied-block marker remain in a
  single Pebble batch.
- The CLI `mingwe init` runs recovery and then performs a supply audit, printing
  fixed supply, account total, fee pool, and reserve.
- A prior ledger with the same genesis configuration hash but without supply
  metadata receives a one-time accounting metadata migration. Existing account
  balances plus fees must fit the configured supply; the remainder becomes
  reserve. A different genesis configuration hash is rejected.

## Test coverage added

- Genesis supply and reserve accounting.
- Fee collection preserves total fixed supply.
- Direct balance mutation is rejected after genesis.
- Genesis allocation overflow is rejected before state is written.
- The audit detects out-of-band balance corruption.
- ABCI commit checks account total, fee pool, reserve, and fixed supply.

## Run on Windows PowerShell

Back up the `data` directory first, then overlay the patch files. From the
project root run:

```powershell
gofmt -w state/state.go state/block.go state/supply_invariant_test.go cmd/mingwe/main.go abciapp/app.go abciapp/app_test.go
go test ./...
go vet ./...
go build ./...
go run ./cmd/mingwe init
```

The final command should print `Fixed supply audit: PASS`. If it fails due to a
mismatched genesis hash, do not delete or reset the database blindly: preserve
`data` and inspect the genesis/configuration change first.

## Scope / remaining limitations

This protects accounting consistency in the current prototype. It does not yet
implement a spendable treasury/reserve policy, fee distribution, a Merkle state
root, state proofs, gas metering, or public-network security. No genesis balances
or the configured fixed supply are changed by this patch.
