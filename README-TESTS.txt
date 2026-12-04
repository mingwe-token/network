MINGWE combined transaction hardening test patch (tests only)

Apply this ZIP to repository root:
  C:\Users\ACER\Pictures\mingwe-chain

Files replaced/added:
- state/block_hardening_test.go (new; nonce sequencing/jump, multi-tx atomicity)
- execution/recovery_test.go (new; simulated crash boundary/reopen/replay)

No production source, wallet, config, or data directory is modified.

Run:
  gofmt -w .\state\block_hardening_test.go .\execution\recovery_test.go
  go test ./state ./execution -v
  go test ./...
  go vet ./...
  go build ./...
  go test -race ./...

The recovery test uses temporary Pebble databases. It simulates a process interruption by durably committing the block, closing both databases before state apply, reopening them, and replaying the stored block twice. This tests the designed recovery window; it is not an OS-level forced kill/power-loss test.
