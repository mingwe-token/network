# MINGWE Online Development Node — staged deployment

This deployment pack adds an operational smoke checker and Linux systemd units to the existing source snapshot. It does **not** make the protocol production-ready, create validator keys, migrate state, or alter either genesis file.

## 0. Preserve existing local work

1. Use this package as a source overlay on the MINGWE working directory you intend to continue.
2. Keep `config/genesis.json`, wallet files, `data/`, and your existing Comet home. Do not reset or reinitialize a chain with existing state.
3. Take a filesystem/database-consistent backup before moving the node to a VPS. Stop both services before copying Pebble or Comet data directories.
4. Confirm the application and Comet genesis chain IDs are both `mingwe-dev-1` for the current dev chain.

## 1. Build on a machine with the repository's Go toolchain

`go.mod` currently requires Go 1.26. Use that toolchain (or the exact compatible project toolchain); do not downgrade `go.mod` merely to satisfy an older machine.

```bash
gofmt -w ./cmd/mingwe-nodecheck

go test ./...
go vet ./...
go build ./...
go build -o ./bin/mingwe-abci ./cmd/mingwe-abci
go build -o ./bin/mingwe-tx ./cmd/mingwe-tx
go build -o ./bin/mingwe-nodecheck ./cmd/mingwe-nodecheck
```

The source snapshot was not freshly validated with Go 1.26 in the assistant's environment. Run these commands in the user's actual Go 1.26 environment and keep the output with the release candidate.

## 2. First online milestone: one VPS / one validator

This is an online development smoke test, not a decentralized public testnet.

- Use a persistent SSD/NVMe volume for `/var/lib/mingwe`.
- Install compiled binaries under `/opt/mingwe/bin`, app genesis under `/opt/mingwe/config`, and initialize/restore the Comet home at `/var/lib/mingwe/comet` only after confirming the validator identity and genesis.
- Create a dedicated OS account `mingwe`; keep private validator keys readable only by that account.
- Install the units in `deploy/systemd/` using `deploy/scripts/install-systemd.sh`.
- Enable/start services only after the paths and Comet home are confirmed. The installer intentionally does not initialize or reset Comet state.
- App ABCI listens on `127.0.0.1:26658` in the unit. Do not publish it.
- Keep Comet RPC at `127.0.0.1:26657` or a private interface. Do not expose unrestricted RPC to the internet.
- For a public peer, expose only P2P `26656/tcp` as required. Add peers/seeds intentionally; do not open every port.

Verify on the VPS:

```bash
/opt/mingwe/bin/mingwe-nodecheck -rpc http://127.0.0.1:26657 -chain-id mingwe-dev-1
curl -fsS http://127.0.0.1:26657/status
journalctl -u mingwe-abci -u cometbft --since '10 minutes ago'
```

From a separate machine, verify peer connectivity over the configured P2P port. Do not use a successful local status check as evidence of a multi-validator network.

## 3. External transaction smoke test

Use the existing Comet-aware transaction CLI, not the legacy local-chain transfer command:

```bash
./bin/mingwe-tx account <KNOWN_ADDRESS> http://127.0.0.1:26657
./bin/mingwe-tx transfer <TEST_WALLET_FILE> <RECIPIENT_ADDRESS> <AMOUNT_BASE_UNITS> <FEE_BASE_UNITS> http://127.0.0.1:26657
./bin/mingwe-tx account <RECIPIENT_ADDRESS> http://127.0.0.1:26657
```

A committed transfer must show a transaction hash and block height and then the recipient's updated balance. Verify persistence after a controlled service restart. Use only a test wallet: the current wallet JSON stores plaintext private-key bytes.

## 4. Public testnet gate (not included/claimed complete)

Before calling it a public testnet, finish and document at least:

- Independent validator operators and a tested validator set; multiple nodes on one VPS are not decentralization.
- Reproducible genesis and documented validator onboarding/key backup/rotation.
- Multi-node transaction, restart, catch-up, snapshot/restore, and fault-injection tests.
- Deterministic application state commitment/AppHash protocol design.
- Exact ABCI transaction-result replay semantics.
- Gas/resource metering and fee policy (current `GasLimit` is a placeholder).
- RPC authentication/limits, monitoring, alerting, backup recovery, upgrade procedure, and incident response.
- Independent security review.

The current project remains a development chain. Do not advertise mainnet, native staking-based PoS, state proofs, or production-safe funds until the corresponding protocol work is implemented and verified.
