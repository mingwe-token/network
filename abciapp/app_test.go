package abciapp

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/mingwe-chain/mingwe/transaction"
)

func TestABCIInitFinalizeCommitTransfer(t *testing.T) {
	dir := t.TempDir()
	genesisPath := filepath.Join(dir, "genesis.json")

	genesis := `{
	  "chain_id":"mingwe-dev-1",
	  "native_denom":"umingwe",
	  "decimals":6,
	  "fixed_supply":"1000000",
	  "consensus":"cometbft",
	  "monetary_policy":{
	    "inflation":0,
	    "mint_staking_rewards":false,
	    "validator_rewards":"transaction_fees"
	  },
	  "initial_validators":[],
	  "allocations":[
	    {
	      "address":"%s",
	      "amount":"100000"
	    }
	  ]
	}`

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	sender := transaction.Address(pub)

	if err := os.WriteFile(
		genesisPath,
		[]byte(fmt.Sprintf(genesis, sender)),
		0600,
	); err != nil {
		t.Fatal(err)
	}

	app, err := New(
		filepath.Join(dir, "app-data"),
		genesisPath,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	_, err = app.InitChain(
		context.Background(),
		&abci.RequestInitChain{
			ChainId: "mingwe-dev-1",
			Time:    time.Now(),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	tx := transaction.Transaction{
		ChainID:  "mingwe-dev-1",
		To:       "1111111111111111111111111111111111111111",
		Amount:   250,
		Nonce:    0,
		GasLimit: 1,
		Fee:      10,
	}

	if err := tx.Sign(priv); err != nil {
		t.Fatal(err)
	}

	raw, err := json.Marshal(tx)
	if err != nil {
		t.Fatal(err)
	}

	blockHash := make([]byte, 32)
	blockHash[0] = 1

	response, err := app.FinalizeBlock(
		context.Background(),
		&abci.RequestFinalizeBlock{
			Height: 1,
			Hash:   blockHash,
			Txs:    [][]byte{raw},
			Time:   time.Now(),
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(response.TxResults) != 1 {
		t.Fatalf(
			"expected 1 transaction result, got %d",
			len(response.TxResults),
		)
	}

	if response.TxResults[0].Code != 0 {
		t.Fatalf(
			"transaction rejected: %+v",
			response.TxResults[0],
		)
	}

	_, err = app.Commit(
		context.Background(),
		&abci.RequestCommit{},
	)
	if err != nil {
		t.Fatal(err)
	}

	// Baca saldo dari ledger yang sudah dibuka oleh app.
	// Jangan membuka database ledger kedua kali di Windows.
	from, err := app.ledger.GetAccount(sender)
	if err != nil {
		t.Fatal(err)
	}

	to, err := app.ledger.GetAccount(tx.To)
	if err != nil {
		t.Fatal(err)
	}

	// Saldo awal: 100000
	// Transfer:   250
	// Fee:         10
	// Saldo akhir: 99740
	if from.Balance != 99740 {
		t.Fatalf(
			"unexpected sender balance: got %d, want 99740",
			from.Balance,
		)
	}

	if from.Nonce != 1 {
		t.Fatalf(
			"unexpected sender nonce: got %d, want 1",
			from.Nonce,
		)
	}

	if to.Balance != 250 {
		t.Fatalf(
			"unexpected recipient balance: got %d, want 250",
			to.Balance,
		)
	}

	info, err := app.Info(
		context.Background(),
		&abci.RequestInfo{},
	)
	if err != nil {
		t.Fatal(err)
	}

	if info.LastBlockHeight != 1 {
		t.Fatalf(
			"expected app height 1, got %d",
			info.LastBlockHeight,
		)
	}
	supply, err := app.ledger.AuditSupplyInvariant()
	if err != nil {
		t.Fatalf("fixed supply invariant failed after ABCI commit: %v", err)
	}
	if supply.FixedSupply != 1_000_000 || supply.AccountBalances != 99_990 || supply.FeePool != 10 || supply.Unallocated != 900_000 {
		t.Fatalf("unexpected committed supply snapshot: %+v", supply)
	}
}
