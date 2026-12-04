package transaction

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
)

func AddressFromPublicKey(publicKey ed25519.PublicKey) string {
	hash := sha256.Sum256(publicKey)
	return "mingwe1" + hex.EncodeToString(hash[:20])
}

func (tx Transaction) SigningBytes() []byte {
	data := make([]byte, 0, 128)

	appendString := func(value string) {
		length := make([]byte, 4)
		binary.BigEndian.PutUint32(length, uint32(len(value)))
		data = append(data, length...)
		data = append(data, []byte(value)...)
	}

	appendString(tx.ChainID)
	appendString(tx.Sender)
	appendString(tx.Recipient)

	number := make([]byte, 8)
	binary.BigEndian.PutUint64(number, tx.Amount)
	data = append(data, number...)

	binary.BigEndian.PutUint64(number, tx.Nonce)
	data = append(data, number...)

	return data
}

func (tx *Transaction) Sign(privateKey ed25519.PrivateKey) error {
	if len(privateKey) != ed25519.PrivateKeySize {
		return fmt.Errorf("invalid Ed25519 private key")
	}

	publicKey := privateKey.Public().(ed25519.PublicKey)
	tx.PublicKey = append([]byte(nil), publicKey...)
	tx.Signature = ed25519.Sign(privateKey, tx.SigningBytes())

	return nil
}

func (tx Transaction) VerifySignature(publicKey ed25519.PublicKey) bool {
	if len(publicKey) != ed25519.PublicKeySize {
		return false
	}
	if len(tx.Signature) != ed25519.SignatureSize {
		return false
	}

	return ed25519.Verify(publicKey, tx.SigningBytes(), tx.Signature)
}

func (tx Transaction) VerifySender() bool {
	if len(tx.PublicKey) != ed25519.PublicKeySize {
		return false
	}

	publicKey := ed25519.PublicKey(tx.PublicKey)

	if AddressFromPublicKey(publicKey) != tx.Sender {
		return false
	}

	return tx.VerifySignature(publicKey)
}
