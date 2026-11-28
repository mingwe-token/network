package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/mingwe-chain/mingwe/chain"
	"github.com/mingwe-chain/mingwe/execution"
	"github.com/mingwe-chain/mingwe/genesis"
	"github.com/mingwe-chain/mingwe/state"
	"github.com/mingwe-chain/mingwe/transaction"
	"github.com/mingwe-chain/mingwe/wallet"
)

const (
	chainID    = "mingwe-dev-1"
	dataDir    = "data"
	walletPath = "data/wallet.json"
	statePath  = "data/state"
	chainPath  = "data/chain"
	version    = "0.1.0-dev"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	var err error

	switch os.Args[1] {
	case "init":
		err = initNode()

	case "status":
		err = showStatus()

	case "wallet":
		err = walletCommand(os.Args[2:])

	case "account":
		err = accountCommand(os.Args[2:])

	case "transfer":
		err = transferCommand(os.Args[2:])

	case "version":
		fmt.Printf("MINGWE Chain v%s\n", version)

	case "help", "-h", "--help":
		printHelp()

	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
		printHelp()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Println("MINGWE Chain")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  mingwe init")
	fmt.Println("  mingwe status")
	fmt.Println("  mingwe wallet create [WALLET_FILE]")
	fmt.Println("  mingwe wallet address [WALLET_FILE]")
	fmt.Println("  mingwe account <ADDRESS>")
	fmt.Println("  mingwe transfer <TO_ADDRESS> <AMOUNT> <FEE> [WALLET_FILE]")
	fmt.Println("  mingwe version")
	fmt.Println("  mingwe help")
	fmt.Println()
	fmt.Println("AMOUNT and FEE use the smallest MINGWE unit.")
}

func walletCommand(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("wallet command required: create or address")
	}

	path := walletPath
	if len(args) == 2 {
		path = args[1]
	}

	switch args[0] {
	case "create":
		if len(args) > 2 {
			return fmt.Errorf("usage: mingwe wallet create [WALLET_FILE]")
		}
		w, err := wallet.Create(path) // O_EXCL in wallet.Save protects existing files.
		if err != nil {
			return fmt.Errorf("create wallet: %w", err)
		}
		fmt.Println("MINGWE wallet created")
		fmt.Println("Address:", w.Address)
		fmt.Println("File:", path)
		fmt.Println()
		fmt.Println("WARNING: Keep your private key secure.")
		return nil

	case "address":
		if len(args) > 2 {
			return fmt.Errorf("usage: mingwe wallet address [WALLET_FILE]")
		}
		w, err := wallet.Load(path)
		if err != nil {
			return fmt.Errorf("load wallet: %w", err)
		}
		fmt.Println(w.Address)
		return nil

	default:
		return fmt.Errorf("unknown wallet command: %s", args[0])
	}
}

func accountCommand(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: mingwe account <ADDRESS>")
	}
	address := args[0]
	if len(address) != 40 {
		return fmt.Errorf("invalid address: expected 40 hexadecimal characters")
	}
	if _, err := hex.DecodeString(address); err != nil {
		return fmt.Errorf("invalid hexadecimal address")
	}

	c, err := chain.Open(chainPath)
	if err != nil {
		return fmt.Errorf("open chain database: %w", err)
	}
	defer c.Close()
	ledger, err := state.OpenLedger(statePath)
	if err != nil {
		return fmt.Errorf("open state database: %w", err)
	}
	defer ledger.Close()
	if err := recoverState(c, ledger); err != nil {
		return fmt.Errorf("recover state: %w (run 'mingwe init' after inspecting data)", err)
	}

	account, err := ledger.GetAccount(address)
	if err != nil {
		return fmt.Errorf("read account: %w", err)
	}
	fmt.Println("MINGWE Account")
	fmt.Println("----------------------")
	fmt.Println("Address:", address)
	fmt.Println("Balance:", account.Balance, "base units")
	fmt.Println("Nonce:  ", account.Nonce)
	return nil
}

func transferCommand(args []string) error {
	if len(args) != 3 && len(args) != 4 {
		return fmt.Errorf("usage: mingwe transfer <TO_ADDRESS> <AMOUNT> <FEE> [WALLET_FILE]")
	}
	toAddress := args[0]
	if len(toAddress) != 40 {
		return fmt.Errorf("invalid recipient address: expected 40 hexadecimal characters")
	}
	if _, err := hex.DecodeString(toAddress); err != nil {
		return fmt.Errorf("recipient address must be hexadecimal")
	}
	amount, err := strconv.ParseUint(args[1], 10, 64)
	if err != nil || amount == 0 {
		return fmt.Errorf("AMOUNT must be a positive integer")
	}
	fee, err := strconv.ParseUint(args[2], 10, 64)
	if err != nil || fee == 0 {
		return fmt.Errorf("FEE must be a positive integer")
	}
	walletFile := walletPath
	if len(args) == 4 {
		walletFile = args[3]
	}
	w, err := wallet.Load(walletFile)
	if err != nil {
		return fmt.Errorf("load wallet %s: %w", walletFile, err)
	}

	c, err := chain.Open(chainPath)
	if err != nil {
		return fmt.Errorf("open chain database: %w", err)
	}
	defer c.Close()
	ledger, err := state.OpenLedger(statePath)
	if err != nil {
		return fmt.Errorf("open state database: %w", err)
	}
	defer ledger.Close()
	if err := recoverState(c, ledger); err != nil {
		return fmt.Errorf("recover state before transfer: %w", err)
	}

	sender, err := ledger.GetAccount(w.Address)
	if err != nil {
		return fmt.Errorf("read sender account: %w", err)
	}
	if amount > ^uint64(0)-fee || sender.Balance < amount+fee {
		return fmt.Errorf("insufficient balance for amount plus fee")
	}

	tx := transaction.Transaction{
		ChainID:  chainID,
		To:       toAddress,
		Amount:   amount,
		Nonce:    sender.Nonce,
		GasLimit: 1, // Development placeholder; gas metering is not implemented yet.
		Fee:      fee,
	}
	if err := tx.Sign(w.PrivateKey); err != nil {
		return fmt.Errorf("sign transaction: %w", err)
	}
	txHash, err := tx.Hash()
	if err != nil {
		return fmt.Errorf("calculate transaction hash: %w", err)
	}
	executor, err := execution.NewExecutor(chainID, ledger)
	if err != nil {
		return fmt.Errorf("create executor: %w", err)
	}
	candidate, err := c.NextBlock([]transaction.Transaction{tx}, time.Now().Unix())
	if err != nil {
		return fmt.Errorf("build candidate block: %w", err)
	}
	if err := executor.ValidateBlock(candidate); err != nil {
		return fmt.Errorf("block preflight failed: %w", err)
	}
	if err := c.CommitBlock(candidate); err != nil {
		return fmt.Errorf("commit block: %w", err)
	}
	if err := executor.ApplyBlock(candidate); err != nil {
		return fmt.Errorf("block %d is persisted but state application failed; stop transfers and run 'mingwe init' for recovery: %w", candidate.Header.Height, err)
	}

	fmt.Println("MINGWE transfer executed")
	fmt.Println("-----------------------")
	fmt.Println("Wallet file:", walletFile)
	fmt.Println("From:       ", w.Address)
	fmt.Println("To:         ", toAddress)
	fmt.Println("Amount:     ", amount, "base units")
	fmt.Println("Fee:        ", fee, "base units")
	fmt.Println("Nonce:      ", sender.Nonce)
	fmt.Println("Tx Hash:    ", txHash)
	fmt.Println("Block:      ", candidate.Header.Height)
	fmt.Println("Block Hash: ", candidate.Hash)
	return nil
}

func initNode() error {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	cfg, allocations, configHash, err := genesis.Load(
		"config/genesis.json",
		chainID,
	)
	if err != nil {
		return fmt.Errorf("load genesis configuration: %w", err)
	}
	fixedSupply, err := strconv.ParseUint(cfg.FixedSupply, 10, 64)
	if err != nil {
		return fmt.Errorf("parse fixed supply: %w", err)
	}

	c, err := chain.Open(chainPath)
	if err != nil {
		return fmt.Errorf("open chain database: %w", err)
	}
	defer c.Close()

	latest, err := c.LatestBlock()
	if err != nil {
		if errors.Is(err, chain.ErrNoGenesis) {
			latest, err = c.InitializeGenesis(time.Now().Unix())
			if err != nil {
				return fmt.Errorf("initialize genesis: %w", err)
			}
		} else {
			return fmt.Errorf("read latest block: %w", err)
		}
	}

	ledger, err := state.OpenLedger(statePath)
	if err != nil {
		return fmt.Errorf("open state database: %w", err)
	}
	defer ledger.Close()

	if err := ledger.ApplyGenesisAllocationsWithSupply(
		allocations,
		fixedSupply,
		configHash,
	); err != nil {
		return fmt.Errorf("apply genesis allocations: %w", err)
	}
	if err := recoverState(c, ledger); err != nil {
		return fmt.Errorf("recover state from stored blocks: %w", err)
	}
	supply, err := ledger.AuditSupplyInvariant()
	if err != nil {
		return fmt.Errorf("fixed-supply audit failed: %w", err)
	}

	fmt.Println("MINGWE node initialized")
	fmt.Printf("Fixed supply audit: PASS (supply=%d, accounts=%d, fees=%d, reserve=%d)\n", supply.FixedSupply, supply.AccountBalances, supply.FeePool, supply.Unallocated)
	fmt.Println("Chain ID:", chainID)
	fmt.Println("Genesis height:", latest.Header.Height)
	fmt.Println("Genesis hash:", latest.Hash)
	fmt.Println("Genesis allocations applied or already verified.")

	return nil
}

// recoverState replays committed blocks whose state batch was not applied,
// using a durable applied-height/hash marker inside the ledger database.
func recoverState(c *chain.Chain, ledger *state.Ledger) error {
	latest, err := c.LatestBlock()
	if err != nil {
		return err
	}
	height, hash, initialized, err := ledger.AppliedBlock()
	if err != nil {
		return err
	}
	if !initialized {
		if latest.Header.Height != 0 {
			return errors.New("state has no genesis marker while chain has advanced")
		}
		if err := ledger.InitializeAppliedGenesis(latest.Hash); err != nil {
			return err
		}
		height, hash, initialized = 0, latest.Hash, true
	}
	if !initialized || height > latest.Header.Height {
		return errors.New("state applied height is ahead of chain")
	}
	if height == latest.Header.Height {
		if hash != latest.Hash {
			return state.ErrBlockHash
		}
		return nil
	}

	executor, err := execution.NewExecutor(chainID, ledger)
	if err != nil {
		return err
	}
	for next := height + 1; next <= latest.Header.Height; next++ {
		stored, err := c.GetBlock(next)
		if err != nil {
			return fmt.Errorf("load block %d for replay: %w", next, err)
		}
		if err := executor.ApplyBlock(stored); err != nil {
			return fmt.Errorf("replay block %d: %w", next, err)
		}
		if next == ^uint64(0) {
			break
		}
	}
	return nil
}

func showStatus() error {
	c, err := chain.Open(chainPath)
	if err != nil {
		return fmt.Errorf("open chain database: %w", err)
	}
	defer c.Close()

	latest, err := c.LatestBlock()
	if err != nil {
		return fmt.Errorf("read latest block: %w", err)
	}

	fmt.Println("MINGWE Chain Status")
	fmt.Println("-------------------")
	fmt.Println("Version: ", version)
	fmt.Println("Chain ID:", chainID)
	fmt.Println("Height:  ", latest.Header.Height)
	fmt.Println("Hash:    ", latest.Hash)
	fmt.Println("Data:    ", dataDir)

	return nil
}
