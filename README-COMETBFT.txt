MINGWE + CometBFT ABCI integration patch (development prototype)
================================================================

Files:
- abciapp/app.go: ABCI++ application adapter for MINGWE's existing transaction/state ledger.
- abciapp/app_test.go: init -> finalize -> commit -> balance integration test.
- cmd/mingwe-abci/main.go: TCP ABCI server for CometBFT.
- README-COMETBFT.txt: setup/run steps.

Safety:
- This patch uses a NEW state database: data/comet-state/ledger.
- It does not use or overwrite the existing data/chain, data/state, data/wallet.json,
  data/wallet-2.json, or legacy local-chain blocks.
- Keep the existing genesis config at config/genesis.json.
- The genesis config's chain_id must remain mingwe-dev-1.
- Do not run the old `mingwe transfer` CLI against the CometBFT app database.

Integration scope:
- CometBFT v0.38.26, ABCI 2.0.
- MINGWE signed transactions are JSON-encoded for initial testnet transport.
- The existing explicit tx Fee is charged; this patch does NOT finalize a gas-price schedule.
- Existing GasLimit is currently a development placeholder (CLI sets 1). No metered gas is claimed.
- FinalizeBlock preflights transactions in order. Invalid txs receive non-zero result codes and are omitted; valid transactions commit atomically in Commit.
- AppHash is currently a deterministic block-checkpoint hash (Comet block hash), not a state Merkle root.
- This initial integration does NOT implement MINGWE native staking/validator-set economics. CometBFT's consensus validator set is configured in its own node genesis for this development network.

Install dependency:
  go get github.com/cometbft/cometbft@v0.38.26
  go mod tidy

Then:
  gofmt -w .\abciapp\app.go .\abciapp\app_test.go .\cmd\mingwe-abci\main.go
  go test ./abciapp ./...
  go vet ./...
  go build ./...

Run instructions are in README-COMETBFT.txt.
- cmd/mingwe-tx: query committed account state and sign/broadcast a transfer
  using CometBFT's local RPC (for the initial online devnet smoke test).
