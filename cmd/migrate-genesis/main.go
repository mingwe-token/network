package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/mingwe-chain/mingwe/chain"
	"github.com/mingwe-chain/mingwe/genesis"
	"github.com/mingwe-chain/mingwe/state"
)

const (
	knownOldGenesisHash = "a7ca0946d02b1d700143cbd717c823fcf0514d482e2d1cc02f597d27e831dda9"
	expectedBlockHash   = "fdfadb0ea766ad2cfa70e04454d2092351561ff618a1313ba2f8e52e8a67216a"
	expectedSender      = "263505a6b0b0c825ae545159b9bd64e414ae59d5"
	expectedRecipient   = "d895f1dcb502f843a78ff58bb41c99a6be38cbbd"
)

func main() {
	dataDir := "data"
	apply := false
	for i := 1; i < len(os.Args); i++ {
		switch os.Args[i] {
		case "--apply":
			apply = true
		case "--data":
			if i+1 >= len(os.Args) {
				fatal("--data requires a directory")
			}
			i++
			dataDir = os.Args[i]
		default:
			fatal("usage: go run ./cmd/migrate-genesis [--data DIR] [--apply]")
		}
	}

	cfg, allocations, newHash, err := genesis.Load("config/genesis.json", "mingwe-dev-1")
	if err != nil {
		fatal("load current genesis: %v", err)
	}
	supply, err := strconv.ParseUint(cfg.FixedSupply, 10, 64)
	if err != nil {
		fatal("parse fixed supply: %v", err)
	}
	if allocations[expectedSender] != 1_000_000_000 || len(allocations) != 1 {
		fatal("migration refused: current genesis allocation is not the reviewed allocation")
	}

	chainDir := filepath.Join(dataDir, "chain")
	stateDir := filepath.Join(dataDir, "state")
	c, err := chain.Open(chainDir)
	if err != nil {
		fatal("open chain: %v", err)
	}
	defer c.Close()

	latest, err := c.LatestBlock()
	if err != nil {
		fatal("read chain tip: %v", err)
	}
	if latest.Header.Height != 1 || latest.Hash != expectedBlockHash {
		fatal("migration refused: chain tip differs from reviewed height/hash")
	}
	if err := latest.Validate(); err != nil {
		fatal("migration refused: block validation failed: %v", err)
	}
	if len(latest.Transactions) != 1 {
		fatal("migration refused: expected exactly one transaction in block 1")
	}
	tx := latest.Transactions[0]
	if tx.ChainID != "mingwe-dev-1" ||
		tx.From != expectedSender ||
		tx.To != expectedRecipient ||
		tx.Amount != 1000 ||
		tx.Fee != 10 ||
		tx.Nonce != 0 {
		fatal("migration refused: stored transaction differs from reviewed transaction")
	}
	if err := tx.Verify(); err != nil {
		fatal("migration refused: transaction signature invalid: %v", err)
	}

	ledger, err := state.OpenLedger(stateDir)
	if err != nil {
		fatal("open ledger: %v", err)
	}
	defer ledger.Close()

	height, hash, initialized, err := ledger.AppliedBlock()
	if err != nil {
		fatal("read applied marker: %v", err)
	}
	if !initialized || height != 1 || hash != expectedBlockHash {
		fatal("migration refused: ledger applied marker does not match block 1")
	}

	fmt.Println("Preflight PASS")
	fmt.Println("Data directory:", dataDir)
	fmt.Println("Old marker:", knownOldGenesisHash)
	fmt.Println("New marker:", newHash)
	fmt.Println("Fixed supply:", supply)
	fmt.Println("Block 1 and transaction signature: PASS")
	fmt.Println("Applied state marker: PASS")
	fmt.Println("Expected accounts total: 999999990")
	fmt.Println("Expected fee pool: 10")
	fmt.Println("Reserve after migration:", supply-1_000_000_000)
	if !apply {
		fmt.Println("DRY RUN only. No database changes made.")
		fmt.Println("Add --apply only after this dry run is against a disposable backup copy.")
		return
	}

	if err := ledger.MigrateGenesisMetadata(
		knownOldGenesisHash,
		newHash,
		supply,
		1,
		expectedBlockHash,
		999_999_990,
		10,
	); err != nil {
		fatal("migration failed: %v", err)
	}
	fmt.Println("Migration committed atomically; account/nonce/fee/block data preserved.")
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "ERROR: "+format+"\n", args...)
	os.Exit(1)
}

// Keep errors imported in this standalone helper's Go version compatibility.
var _ = errors.Is
