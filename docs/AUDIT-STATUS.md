# MINGWE Audit Status — Source Snapshot Review

This document records issues identified during a source-level review of the uploaded development snapshot. It is not an external security audit.

## Fixed in this patch

- README and architecture documentation now describe CometBFT as the BFT consensus engine, not token-staking PoS or PoW.
- Roadmap now includes explicit fixed-supply accounting, state commitment, recovery, wallet/RPC security, and independent review milestones.
- Documentation explicitly warns that the legacy local-chain path and CometBFT ABCI state database are separate.
- Documentation does not claim that current AppHash is a state root.

## Open protocol/security work — do not treat as resolved

### High priority
1. **Application state commitment:** current ABCI `AppHash` is the CometBFT block hash, not a deterministic state root. A correct state commitment is a protocol-level change and must be implemented across genesis, FinalizeBlock, Commit, Info, and recovery, then tested on a fresh chain.
2. **Supply accounting:** the genesis allocation (`1000000000` base units) is below fixed supply (`1000000000000` base units), and the current ledger explicitly records the difference as `unallocated` reserve. The invariant is implemented as account balances + fee pool + reserve = fixed supply. The reserve is non-spendable and is not an account or mint permission. A future treasury/reserve policy remains undefined.
3. **Wallet key storage:** the prototype wallet JSON contains plaintext private-key bytes. Test-only; never use for real funds. Use encrypted key storage or a well-reviewed external signer before public use.
4. **Gas:** gas metering is not implemented; the CLI's gas limit is a placeholder. Do not advertise fee-per-gas or gas-based resource protection yet.
5. **RPC/P2P security:** keep development RPC/ABCI interfaces private until access controls, rate limits, and deployment hardening are complete.

### Additional validation
- Mempool nonce reservation/replacement policy: CheckTx is a precheck; block execution remains authoritative.
- Cross-node deterministic execution and validator-set operations.
- Chain replay/recovery integrity, snapshot restore, and fault-injection tests.
- Review error handling around a block persisted before state application.
- Independent code/security review before public testnet.

## Patch application

Extract the patch archive over the existing project directory. It contains source and documentation only; local databases, wallet files, and backup folders are intentionally excluded and are not overwritten.


## Consolidated audit pass (2026-11-28)

- Transaction validation now rejects `GasLimit` values above `MaxInt64`, preventing wraparound when ABCI reports gas through signed `int64` fields. This is a representational safety bound only; it does not implement gas metering or resource-based fee calculation.
- Added regression tests for the boundary and overflow case.
- Corrected the supply-accounting note: the existing implementation already tracks genesis remainder as non-spendable reserve and audits the fixed-supply equation.
- Package sanitation: runtime databases, backups, local wallet JSON/private keys, local logs, and `.git` metadata are excluded from the deliverable archive.

## Still open after this pass

- Persist and replay exact ABCI transaction results for an already committed block. Current replay path returns all transactions as success, which can diverge from original per-transaction results.
- Replace full-account-scan supply checks on every mutation with a carefully maintained aggregate counter plus periodic full audit. This requires atomic updates across genesis, migration, transfer, direct transaction, and block execution; it is not changed in this patch because it must be implemented and validated as one state-schema migration.
- Design a deterministic application state root/AppHash as a protocol version change. Current block-hash checkpoint is not a state root.
- Encrypt wallet secrets or integrate an external signer; plaintext wallet format remains development-only.
- Harden RPC/P2P deployment, rate limiting, validator lifecycle, and multi-node recovery.
- Execute full test/vet/build on Go 1.26 and run multi-node/recovery tests before public testnet.
