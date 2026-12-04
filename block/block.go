package block

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/mingwe-chain/mingwe/transaction"
)

var (
	ErrInvalidHeight    = errors.New("invalid block height")
	ErrInvalidPrevHash  = errors.New("invalid previous block hash")
	ErrInvalidTxRoot    = errors.New("invalid transaction root")
	ErrInvalidBlockHash = errors.New("invalid block hash")
	ErrInvalidTimestamp = errors.New("invalid block timestamp")
)

type Header struct {
	Height          uint64
	PreviousHash    string
	Timestamp       int64
	TransactionRoot string
}

type Block struct {
	Header       Header
	Transactions []transaction.Transaction
	Hash         string
}

// CalculateTransactionRoot creates a deterministic transaction root.
func CalculateTransactionRoot(
	txs []transaction.Transaction,
) (string, error) {
	var buffer bytes.Buffer

	for i := range txs {
		hash, err := txs[i].Hash()
		if err != nil {
			return "", fmt.Errorf("transaction %d: %w", i, err)
		}

		decoded, err := hex.DecodeString(hash)
		if err != nil {
			return "", err
		}

		buffer.Write(decoded)
	}

	root := sha256.Sum256(buffer.Bytes())
	return hex.EncodeToString(root[:]), nil
}

// CalculateHash calculates the block header hash.
func (b *Block) CalculateHash() (string, error) {
	root, err := CalculateTransactionRoot(b.Transactions)
	if err != nil {
		return "", err
	}

	b.Header.TransactionRoot = root

	var buffer bytes.Buffer
	var number [8]byte

	binary.BigEndian.PutUint64(number[:], b.Header.Height)
	buffer.Write(number[:])

	binary.BigEndian.PutUint64(number[:], uint64(b.Header.Timestamp))
	buffer.Write(number[:])

	if b.Header.PreviousHash != "" {
		previousHash, err := hex.DecodeString(b.Header.PreviousHash)
		if err != nil || len(previousHash) != 32 {
			return "", ErrInvalidPrevHash
		}
		buffer.Write(previousHash)
	}

	txRoot, err := hex.DecodeString(root)
	if err != nil {
		return "", err
	}
	buffer.Write(txRoot)

	hash := sha256.Sum256(buffer.Bytes())
	return hex.EncodeToString(hash[:]), nil
}

// Validate verifies the block structure and hash.
func (b *Block) Validate() error {
	if b.Header.Timestamp < 0 {
		return ErrInvalidTimestamp
	}

	if b.Header.Height == 0 {
		if b.Header.PreviousHash != "" {
			return ErrInvalidPrevHash
		}
	} else {
		if len(b.Header.PreviousHash) != 64 {
			return ErrInvalidPrevHash
		}

		if _, err := hex.DecodeString(b.Header.PreviousHash); err != nil {
			return ErrInvalidPrevHash
		}
	}

	root, err := CalculateTransactionRoot(b.Transactions)
	if err != nil {
		return fmt.Errorf("calculate transaction root: %w", err)
	}

	if root != b.Header.TransactionRoot {
		return ErrInvalidTxRoot
	}

	calculatedHash, err := b.CalculateHash()
	if err != nil {
		return err
	}

	if calculatedHash != b.Hash {
		return ErrInvalidBlockHash
	}

	return nil
}
