package execution

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	"github.com/mingwe-chain/mingwe/state"
	"github.com/mingwe-chain/mingwe/transaction"
)

func TestExecuteTransaction(t *testing.T) {
	_, senderKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	recipientPublicKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	sender := transaction.Address(senderKey.Public().(ed25519.PublicKey))
	recipient := transaction.Address(recipientPublicKey)

	ledger, err := state.OpenLedger(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer ledger.Close()

	if err := ledger.SetBalance(sender, 1000); err != nil {
		t.Fatal(err)
	}

	executor, err := NewExecutor("mingwe-local-1", ledger)
	if err != nil {
		t.Fatal(err)
	}

	tx := &transaction.Transaction{
		ChainID:  "mingwe-local-1",
		To:       recipient,
		Amount:   100,
		Nonce:    0,
		GasLimit: 21000,
		Fee:      2,
	}

	if err := tx.Sign(senderKey); err != nil {
		t.Fatal(err)
	}

	hash, err := executor.Execute(tx)
	if err != nil {
		t.Fatal(err)
	}
	if hash == "" {
		t.Fatal("transaction hash is empty")
	}

	senderAccount, err := ledger.GetAccount(sender)
	if err != nil {
		t.Fatal(err)
	}

	recipientAccount, err := ledger.GetAccount(recipient)
	if err != nil {
		t.Fatal(err)
	}

	feePool, err := ledger.FeePool()
	if err != nil {
		t.Fatal(err)
	}

	if senderAccount.Balance != 898 {
		t.Fatalf("sender balance = %d, want 898", senderAccount.Balance)
	}
	if senderAccount.Nonce != 1 {
		t.Fatalf("sender nonce = %d, want 1", senderAccount.Nonce)
	}
	if recipientAccount.Balance != 100 {
		t.Fatalf("recipient balance = %d, want 100", recipientAccount.Balance)
	}
	if feePool != 2 {
		t.Fatalf("fee pool = %d, want 2", feePool)
	}
}
