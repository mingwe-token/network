package transaction

import (
	"crypto/ed25519"
	"crypto/rand"
	"strings"
	"testing"
)

func TestSignAndVerify(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	recipientKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	tx := Transaction{
		ChainID:  "mingwe-dev-1",
		To:       Address(recipientKey),
		Amount:   100,
		Nonce:    0, // First transaction nonce is zero.
		GasLimit: 21000,
		Fee:      10,
	}

	if err := tx.Sign(privateKey); err != nil {
		t.Fatal(err)
	}

	if tx.From != Address(publicKey) {
		t.Fatal("sender address mismatch")
	}

	if err := tx.Verify(); err != nil {
		t.Fatalf("verification failed: %v", err)
	}

	hash, err := tx.Hash()
	if err != nil {
		t.Fatal(err)
	}
	if hash == "" {
		t.Fatal("transaction hash is empty")
	}
}

func TestTamperedTransactionRejected(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	recipientKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	tx := Transaction{
		ChainID:  "mingwe-dev-1",
		To:       Address(recipientKey),
		Amount:   100,
		Nonce:    0,
		GasLimit: 21000,
		Fee:      10,
	}

	if err := tx.Sign(privateKey); err != nil {
		t.Fatal(err)
	}

	// Change amount after signing.
	tx.Amount = 999

	if err := tx.Verify(); err == nil {
		t.Fatal("tampered transaction should be rejected")
	}
}

func TestUppercaseRecipientAddressRejected(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	recipientKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tx := Transaction{
		ChainID: "mingwe-dev-1",
		To:      strings.ToUpper(Address(recipientKey)),
		Amount:  1, Nonce: 0, GasLimit: 1, Fee: 1,
	}
	if err := tx.Sign(privateKey); err == nil {
		t.Fatal("uppercase address should be rejected")
	}
}

func TestGasLimitCannotOverflowABCIInt64(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	recipientKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tx := Transaction{
		ChainID:  "mingwe-dev-1",
		To:       Address(recipientKey),
		Amount:   1,
		Nonce:    0,
		GasLimit: MaxGasLimit + 1,
		Fee:      1,
	}
	if err := tx.Sign(privateKey); err == nil {
		t.Fatal("gas limit above int64 range must be rejected")
	}
}

func TestGasLimitAcceptsABCIInt64Maximum(t *testing.T) {
	_, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	recipientKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tx := Transaction{
		ChainID:  "mingwe-dev-1",
		To:       Address(recipientKey),
		Amount:   1,
		Nonce:    0,
		GasLimit: MaxGasLimit,
		Fee:      1,
	}
	if err := tx.Sign(privateKey); err != nil {
		t.Fatalf("maximum representable gas limit should be accepted: %v", err)
	}
	if err := tx.Verify(); err != nil {
		t.Fatal(err)
	}
}
