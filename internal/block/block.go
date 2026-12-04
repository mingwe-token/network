package block

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"

	"github.com/mingwe-chain/mingwe/internal/transaction"
)

type Header struct {
	ChainID      string
	Height       uint64
	Timestamp    int64
	PreviousHash []byte
	AppHash      []byte
}

type Block struct {
	Header       Header
	Transactions []transaction.Transaction
}

func (b *Block) Hash() [32]byte {
	var buffer bytes.Buffer

	writeString(&buffer, b.Header.ChainID)
	writeUint64(&buffer, b.Header.Height)
	writeInt64(&buffer, b.Header.Timestamp)
	writeBytes(&buffer, b.Header.PreviousHash)
	writeBytes(&buffer, b.Header.AppHash)

	writeUint64(&buffer, uint64(len(b.Transactions)))

	for _, tx := range b.Transactions {
		writeString(&buffer, tx.ChainID)
		writeString(&buffer, tx.Sender)
		writeString(&buffer, tx.Recipient)
		writeUint64(&buffer, tx.Amount)
		writeUint64(&buffer, tx.Nonce)
		writeBytes(&buffer, tx.PublicKey)
		writeBytes(&buffer, tx.Signature)
	}

	return sha256.Sum256(buffer.Bytes())
}

func writeString(buffer *bytes.Buffer, value string) {
	writeBytes(buffer, []byte(value))
}

func writeBytes(buffer *bytes.Buffer, value []byte) {
	writeUint64(buffer, uint64(len(value)))
	buffer.Write(value)
}

func writeUint64(buffer *bytes.Buffer, value uint64) {
	_ = binary.Write(buffer, binary.BigEndian, value)
}

func writeInt64(buffer *bytes.Buffer, value int64) {
	_ = binary.Write(buffer, binary.BigEndian, value)
}
