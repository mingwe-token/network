# MINGWE Architecture Notes

## Consensus

MINGWE uses **CometBFT as its Byzantine Fault Tolerant consensus engine**.

CometBFT is not Proof of Work and is not, by itself, token-staking Proof of Stake. Consensus validators are configured with voting power at the CometBFT layer. MINGWE's application does not use token staking to select consensus validators.

Do not describe the project as a PoS chain merely because CometBFT uses validators.

## Monetary policy

- Genesis declares a fixed supply.
- Inflation is configured as zero.
- Staking reward minting is disabled.
- Transaction fees are collected by the application.
- Fee distribution must be explicitly specified and implemented before public testnet.

A fixed-supply declaration in genesis is not sufficient by itself. The application must enforce supply invariants and account for every unit, including unallocated/treasury amounts.

## State and persistence

Use persistent local SSD/NVMe for each node's live database. Cloud object storage is suitable for backups and snapshots, not as the active database directory.

The legacy local-chain database and the CometBFT ABCI application's database are separate paths. Do not assume transactions in one path automatically appear in the other.

## Current prototype limitation

The ABCI application currently returns the CometBFT block hash as `AppHash`. This is a block checkpoint, **not a deterministic commitment to the MINGWE application state**. Do not claim state proofs, light-client-verifiable application state, or state-root agreement based on this value.

A proper state commitment must be designed and tested as a protocol change, including genesis, FinalizeBlock, Commit, Info/recovery, and deterministic serialization. Do not change it casually on an initialized network.

## Before testnet

Require:
- deterministic state-root design and cross-node agreement
- complete fixed-supply/accounting invariants
- transaction gas/fee rules
- crash recovery and snapshot restore
- quorum-loss and network-partition tests
- database corruption drills
- wallet key protection
- RPC/P2P security review
- upgrade and rollback tests
- independent security review
