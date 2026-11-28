MINGWE guarded genesis metadata migration

This helper is narrowly pinned to the observed chain/block/transaction and
state totals. It is not a reset tool. It only updates:
- meta:fixed_supply
- meta:unallocated_reserve
- meta:genesis_config_hash

It does not change account balances, nonces, fee pool, chain blocks, or applied
block markers.

IMPORTANT:
1. Keep the original data and existing backups untouched.
2. Copy a backup into a NEW test folder, preserving the data/chain and data/state
   subfolders. Use the current config/genesis.json.
3. Run the helper without --apply first. It must print Preflight PASS and DRY RUN.
4. Only apply to the disposable test copy, then run mingwe init/status/account
   and your supply audit there.
5. Do not run --apply against the main data folder until the test copy passes.
6. The code is intentionally strict; if your state has changed since the audit,
   it will refuse to migrate.
