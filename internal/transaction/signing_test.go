package transaction

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

func TestSignAndVerifySender(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	tx := Transaction{
		ChainID:   "mingwe-dev-1",
		Sender:    AddressFromPublicKey(publicKey),
		Recipient: "mingwe1receiver",
		Amount:    100,
		Nonce:     0,
	}

	if err := tx.Sign(privateKey); err != nil {
		t.Fatal(err)
	}

	if !tx.VerifySender() {
		t.Fatal("valid sender signature rejected")
	}

	tx.Amount = 200
	if tx.VerifySender() {
		t.Fatal("modified transaction must fail verification")
	}

	tx.Amount = 100

	_, wrongPrivateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	tx.Sender = AddressFromPublicKey(wrongPrivateKey.Public().(ed25519.PublicKey))
	if tx.VerifySender() {
		t.Fatal("wrong sender key must fail verification")
	}
}
