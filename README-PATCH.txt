MINGWE local transaction/recovery patch (development milestone)

This patch contains source changes only. It does NOT contain or modify:
- data/state
- data/chain
- data/wallet.json or any other wallet/private key
- config/genesis.json
- backup folders

Apply:
1. Stop any MINGWE process.
2. Make a code-only backup if desired; do not delete data/.
3. Extract this ZIP into the MINGWE repository root and allow source files to be replaced.
4. Run:
   go test ./...
   go vet ./...
   go build ./...

New CLI:
  go run .\cmd\mingwe wallet create data\wallet-2.json
  go run .\cmd\mingwe wallet address data\wallet-2.json
  go run .\cmd\mingwe transfer <TO_ADDRESS> <AMOUNT_BASE_UNITS> <FEE_BASE_UNITS> [WALLET_FILE]

Default transfer sender remains data/wallet.json (the existing genesis wallet).
A custom wallet path can be supplied as the final transfer argument.
Amounts and fees are smallest units (native denom umingwe, 6 decimals).

Recovery behavior:
- Each applied block writes account changes, fee pool, and state applied-height/hash marker in one ledger batch.
- Transfer validates the candidate block against current state, commits the block, then atomically applies its state.
- If the process stops between block commit and state apply, the next account/transfer or `mingwe init` replays committed blocks.
- `mingwe init` now permits an existing chain tip and verifies/replays state instead of refusing solely because height is nonzero.

Scope/limitations:
- This is a local development transaction milestone, not a production-ready L1.
- Gas metering is not implemented; CLI still uses a placeholder gas limit.
- No validator/consensus, peer networking, RPC, explorer, or independent multi-node testnet is implemented by this patch.
- Do not use real funds or expose the development wallet.
