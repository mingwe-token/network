package transaction

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrInvalidAmount  = errors.New("amount must be greater than zero")
	ErrInvalidFee     = errors.New("fee must be greater than zero")
	ErrInvalidNonce   = errors.New("nonce must be greater than zero")
	ErrInvalidGas     = errors.New("gas limit is zero or exceeds the ABCI int64 range")
	ErrInvalidChain   = errors.New("chain ID cannot be empty")
	ErrInvalidAddress = errors.New("invalid address")
	ErrInvalidKey     = errors.New("invalid public key")
	ErrInvalidSign    = errors.New("invalid signature")
)

// MaxGasLimit is the largest value that can be reported through CometBFT's
// signed int64 GasWanted/GasUsed fields. Gas metering itself is not implemented
// in this prototype; this bound prevents uint64-to-int64 wraparound.
const MaxGasLimit uint64 = 1<<63 - 1

type Transaction struct {
	ChainID  string
	From     string
	To       string
	Amount   uint64
	Nonce    uint64
	GasLimit uint64
	Fee      uint64

	PublicKey []byte
	Signature []byte
}

// Address derives a 20-byte account address from an Ed25519 public key.
func Address(publicKey ed25519.PublicKey) string {
	hash := sha256.Sum256(publicKey)
	return hex.EncodeToString(hash[:20])
}

func (tx *Transaction) validateFields() error {
	if tx.ChainID == "" {
		return ErrInvalidChain
	}
	if tx.Amount == 0 {
		return ErrInvalidAmount
	}
	if tx.Fee == 0 {
		return ErrInvalidFee
	}
	if tx.GasLimit == 0 || tx.GasLimit > MaxGasLimit {
		return ErrInvalidGas
	}
	if len(tx.From) != 40 || len(tx.To) != 40 {
		return ErrInvalidAddress
	}
	if _, err := hex.DecodeString(tx.From); err != nil {
		return ErrInvalidAddress
	}
	if _, err := hex.DecodeString(tx.To); err != nil {
		return ErrInvalidAddress
	}
	// Canonical lowercase addresses prevent duplicate account keys through
	// uppercase/lowercase aliases.
	if strings.ToLower(tx.From) != tx.From || strings.ToLower(tx.To) != tx.To {
		return ErrInvalidAddress
	}
	return nil
}

// signingBytes produces a deterministic binary representation.
// This avoids signing ambiguous JSON formatting.
func (tx *Transaction) signingBytes() ([]byte, error) {
	if err := tx.validateFields(); err != nil {
		return nil, err
	}

	if len(tx.ChainID) > 65535 {
		return nil, fmt.Errorf("chain ID too long")
	}

	data := make([]byte, 0, 128)

	// Chain ID: 2-byte length + bytes.
	var length [2]byte
	binary.BigEndian.PutUint16(length[:], uint16(len(tx.ChainID)))
	data = append(data, length[:]...)
	data = append(data, []byte(tx.ChainID)...)

	from, _ := hex.DecodeString(tx.From)
	to, _ := hex.DecodeString(tx.To)

	data = append(data, from...)
	data = append(data, to...)

	var number [8]byte

	binary.BigEndian.PutUint64(number[:], tx.Amount)
	data = append(data, number[:]...)

	binary.BigEndian.PutUint64(number[:], tx.Nonce)
	data = append(data, number[:]...)

	binary.BigEndian.PutUint64(number[:], tx.GasLimit)
	data = append(data, number[:]...)

	binary.BigEndian.PutUint64(number[:], tx.Fee)
	data = append(data, number[:]...)

	return data, nil
}

// Sign sets the sender address and signs the transaction.
func (tx *Transaction) Sign(privateKey ed25519.PrivateKey) error {
	if len(privateKey) != ed25519.PrivateKeySize {
		return ErrInvalidKey
	}

	publicKey := privateKey.Public().(ed25519.PublicKey)
	tx.PublicKey = append([]byte(nil), publicKey...)
	tx.From = Address(publicKey)

	data, err := tx.signingBytes()
	if err != nil {
		return err
	}

	tx.Signature = ed25519.Sign(privateKey, data)
	return nil
}

// Verify checks the sender address and digital signature.
func (tx *Transaction) Verify() error {
	if err := tx.validateFields(); err != nil {
		return err
	}

	if len(tx.PublicKey) != ed25519.PublicKeySize {
		return ErrInvalidKey
	}
	if len(tx.Signature) != ed25519.SignatureSize {
		return ErrInvalidSign
	}

	publicKey := ed25519.PublicKey(tx.PublicKey)

	if Address(publicKey) != tx.From {
		return ErrInvalidAddress
	}

	data, err := tx.signingBytes()
	if err != nil {
		return err
	}

	if !ed25519.Verify(publicKey, data, tx.Signature) {
		return ErrInvalidSign
	}

	return nil
}

// Hash returns the transaction ID.
func (tx *Transaction) Hash() (string, error) {
	if err := tx.Verify(); err != nil {
		return "", err
	}

	data, err := tx.signingBytes()
	if err != nil {
		return "", err
	}

	data = append(data, tx.Signature...)
	hash := sha256.Sum256(data)

	return hex.EncodeToString(hash[:]), nil
}
