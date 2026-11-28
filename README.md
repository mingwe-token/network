# MINGWE Chain — CometBFT-based L1 development starter

MINGWE is an independent Layer 1 development project using **CometBFT as its Byzantine Fault Tolerant (BFT) consensus engine**.

MINGWE does not use Proof of Work mining or token-staking-based Proof of Stake as its consensus mechanism. CometBFT validators have configured voting power at the consensus layer. This is distinct from token staking.

This repository is a development starter, **not a production blockchain, public-testnet release, or secure mainnet**.

## Open on Windows

Extract the project to a folder such as:

`C:\Users\YOUR_USER\Pictures\mingwe-chain`

Open that folder in VS Code. In PowerShell:

```powershell
go version
go test ./...
go vet ./...
go build ./...
go run ./cmd/mingwe version
```

Install Go from https://go.dev/dl/ and VS Code from https://code.visualstudio.com/.

## Current design direction

- Independent Layer 1 with native MINGWE denomination `umingwe`
- 6 decimal places
- CometBFT BFT consensus engine
- Configured consensus validator set; no token-staking PoS consensus
- No Proof of Work mining
- Fixed genesis supply; no inflation or staking-reward minting
- Transaction fees are collected by the application; final fee distribution policy remains a protocol milestone
- Live node databases belong on persistent local SSD/NVMe; object storage is for backups/snapshots

## Implementation boundaries

The repository contains a local development transaction path, persistent state/block storage, an Ed25519 transaction format, a wallet prototype, and an ABCI application connected to CometBFT.

These components do **not** establish production readiness. In particular:

- ABCI `AppHash` is currently a block-hash checkpoint, not a deterministic Merkle/state root.
- Fixed supply is declared in genesis, but the complete supply accounting/invariant is not yet enforced across all future state transitions.
- Gas metering is not implemented; the CLI currently uses a development placeholder gas limit.
- The wallet stores its private key in a local JSON file. Treat it as a test wallet only; do not use it for real funds.
- RPC/P2P exposure, multi-validator operation, fault testing, state proofs, and independent security review remain incomplete.

See `docs/AUDIT-STATUS.md`, `docs/ARCHITECTURE.md`, and `docs/ROADMAP.md`.

**Do not use this software for real funds.**

## Online development node

See [`docs/ONLINE-DEVNET.md`](docs/ONLINE-DEVNET.md) for the staged VPS deployment, systemd units, network exposure rules, and committed-transaction smoke test. The added `cmd/mingwe-nodecheck` performs read-only CometBFT health, chain-ID, sync, and peer checks.
