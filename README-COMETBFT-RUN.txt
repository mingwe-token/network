MINGWE: connect the existing Go application to CometBFT (Windows / VS Code)
============================================================================

1) Extract this patch into the MINGWE repository root:
   C:\Users\ACER\Pictures\mingwe-chain

2) Check your existing MINGWE genesis file:
   config\genesis.json
   It must keep chain_id = "mingwe-dev-1".
   Do not overwrite your existing wallet or legacy data databases.

3) Add the versioned CometBFT dependency:
   go get github.com/cometbft/cometbft@v0.38.26
   go mod tidy

4) Format and test:
   gofmt -w .\abciapp\app.go .\abciapp\app_test.go .\cmd\mingwe-abci\main.go
   go test ./abciapp ./...
   go vet ./...
   go build ./...

5) Install the CometBFT node executable:
   go install github.com/cometbft/cometbft/cmd/cometbft@v0.38.26

6) Initialize a SEPARATE CometBFT node home. Do not use data\chain or data\state:
   cometbft init --home .\data\comet

7) Set the CometBFT genesis chain ID to match MINGWE's application genesis:
   $g = Get-Content .\data\comet\config\genesis.json -Raw | ConvertFrom-Json
   $g.chain_id = "mingwe-dev-1"
   $g | ConvertTo-Json -Depth 100 | Set-Content .\data\comet\config\genesis.json -Encoding utf8

   Check the generated Comet genesis still has a non-empty validators array for
   this single-node consensus test. If it is empty, stop and report the genesis
   validator section; do not invent a validator key or delete files.

8) Terminal 1 — start the MINGWE ABCI app:
   go run .\cmd\mingwe-abci -data-dir .\data\comet-state -genesis .\config\genesis.json

9) Terminal 2 — start CometBFT:
   cometbft node --home .\data\comet --proxy_app=tcp://127.0.0.1:26658

10) Verify CometBFT RPC locally:
   http://127.0.0.1:26657/status
   http://127.0.0.1:26657/health

Expected first milestone:
- CometBFT creates blocks and reports the MINGWE app height.
- Existing signed MINGWE transactions can be JSON-broadcast to the local RPC,
  after preparing a safe transaction submission command/API.
- Do NOT expose RPC 26657 to the public internet yet. Keep ABCI 26658 loopback-only.
- Do not call this PoS-ready/mainnet. This stage proves CometBFT consensus integration;
  native MINGWE staking, validator economics, fee schedule/gas metering, state Merkle
  commitments, wallet RPC, peer configuration, and public testnet operations remain.

Transaction JSON broadcast:
The app accepts the JSON encoding of transaction.Transaction at ABCI CheckTx.
The next patch should add a safe CLI `tx encode` / `tx broadcast` path; do not manually
construct a transaction by editing its signature fields.

11) Query the committed MINGWE app state:
   go run .\cmd\mingwe-tx account 263505a6b0b0c825ae545159b9bd64e414ae59d5

12) Submit a transfer through CometBFT RPC (amount and fee are base units):
   go run .\cmd\mingwe-tx transfer .\data\wallet.json d895f1dcb502f843a78ff58bb41c99a6be38cbbd 1000 10

13) Verify the recipient's online committed balance:
   go run .\cmd\mingwe-tx account d895f1dcb502f843a78ff58bb41c99a6be38cbbd

This transaction uses the existing MINGWE genesis allocation on the separate
CometBFT state database; it does not replay or modify the old local-chain transfer.
