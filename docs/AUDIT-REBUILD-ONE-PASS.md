# MINGWE Chain — Consolidated Audit/Rebuild Package

Date: 2026-11-28
Source snapshot: branch `audit/cometbft-single-consensus`, commit `0719bc2` (with the uploaded local modifications preserved in source review).

## Purpose

This is a single consolidated baseline package. It avoids applying a sequence of ad-hoc patches. Apply/use this package as a new working copy, then validate it as a whole. The package does not overwrite or migrate an existing chain database.

## Included source change

- Transaction validation rejects gas limits above `2^63-1`, the maximum value representable by ABCI `int64` gas fields. Regression tests cover the boundary.
- This is not gas metering, a gas schedule, or a fee-market implementation. Those remain protocol work.

## Audit conclusions

1. Current ABCI `AppHash` is a block-hash checkpoint, not a state commitment. Do not claim Merkle state root or state proofs.
2. Replay of a committed block currently returns all transaction results as successful. Persisting/replaying exact original results remains a required fix.
3. Supply accounting is present: genesis remainder is recorded as `unallocated` reserve and the invariant is account balances + fees + reserve = fixed supply. Reserve is not spendable.
4. Supply invariant auditing scans account records. It is safe for integrity checking but potentially expensive at scale. Replacing it with aggregate accounting must be done atomically across all ledger mutation paths and introduced as a state-schema migration, not as a partial optimization.
5. Wallet JSON stores plaintext private-key bytes. Use only for development; never place wallet/runtime data in source control or public archives.
6. RPC/P2P hardening, validator lifecycle, deterministic multi-node execution, and crash/recovery validation remain required before public testnet.

## Validation status

The container has Go 1.23.2, while this repository declares Go 1.26.0. The required toolchain download was blocked by unavailable network access. Therefore this package has **not** been certified by `go test`, `go vet`, or `go build` in this environment. Run the commands below with Go 1.26 on the developer machine and retain the logs.

```powershell
gofmt -w transaction/transaction.go transaction/transaction_test.go
go test ./...
go vet ./...
go build ./...
```

Do not use this package as a public/mainnet release. It is an audit-hardening development baseline, not an independent security audit.
