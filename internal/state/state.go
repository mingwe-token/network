package state

import (
	"encoding/binary"
	"fmt"

	"github.com/cockroachdb/pebble"
	"github.com/mingwe-chain/mingwe/internal/storage"
)

type State struct {
	db *storage.DB
}

func New(db *storage.DB) *State {
	return &State{db: db}
}

func balanceKey(address string) []byte {
	return []byte("state/balance/" + address)
}

func nonceKey(address string) []byte {
	return []byte("state/nonce/" + address)
}

func encodeUint64(value uint64) []byte {
	data := make([]byte, 8)
	binary.BigEndian.PutUint64(data, value)
	return data
}

func decodeUint64(data []byte) (uint64, error) {
	if len(data) != 8 {
		return 0, fmt.Errorf("invalid uint64 data length: %d", len(data))
	}
	return binary.BigEndian.Uint64(data), nil
}

func (s *State) GetBalance(address string) (uint64, error) {
	data, err := s.db.Get(balanceKey(address))
	if err == pebble.ErrNotFound {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	return decodeUint64(data)
}

func (s *State) SetBalance(address string, amount uint64) error {
	return s.db.Set(balanceKey(address), encodeUint64(amount))
}

func (s *State) GetNonce(address string) (uint64, error) {
	data, err := s.db.Get(nonceKey(address))
	if err == pebble.ErrNotFound {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	return decodeUint64(data)
}

func (s *State) SetNonce(address string, nonce uint64) error {
	return s.db.Set(nonceKey(address), encodeUint64(nonce))
}

func (s *State) Transfer(from, to string, amount, expectedNonce uint64) error {
	if from == to {
		return fmt.Errorf("sender and recipient must be different")
	}

	if amount == 0 {
		return fmt.Errorf("amount must be greater than zero")
	}

	balance, err := s.GetBalance(from)
	if err != nil {
		return err
	}

	nonce, err := s.GetNonce(from)
	if err != nil {
		return err
	}

	if nonce != expectedNonce {
		return fmt.Errorf("invalid nonce: expected %d, got %d", nonce, expectedNonce)
	}

	if balance < amount {
		return fmt.Errorf("insufficient balance")
	}

	recipientBalance, err := s.GetBalance(to)
	if err != nil {
		return err
	}

	if recipientBalance > ^uint64(0)-amount {
		return fmt.Errorf("recipient balance overflow")
	}

	if nonce == ^uint64(0) {
		return fmt.Errorf("nonce overflow")
	}

	return s.db.SetBatch([]storage.Entry{
		{Key: balanceKey(from), Value: encodeUint64(balance - amount)},
		{Key: balanceKey(to), Value: encodeUint64(recipientBalance + amount)},
		{Key: nonceKey(from), Value: encodeUint64(nonce + 1)},
	})
}

type TransferRequest struct {
	From          string
	To            string
	Amount        uint64
	ExpectedNonce uint64
}

func (s *State) ApplyTransfersWithEntries(transfers []TransferRequest, extraEntries []storage.Entry) error {
	balances := make(map[string]uint64)
	nonces := make(map[string]uint64)

	loadBalance := func(address string) (uint64, error) {
		if value, ok := balances[address]; ok {
			return value, nil
		}

		value, err := s.GetBalance(address)
		if err != nil {
			return 0, err
		}

		balances[address] = value
		return value, nil
	}

	loadNonce := func(address string) (uint64, error) {
		if value, ok := nonces[address]; ok {
			return value, nil
		}

		value, err := s.GetNonce(address)
		if err != nil {
			return 0, err
		}

		nonces[address] = value
		return value, nil
	}

	for _, transfer := range transfers {
		if transfer.From == transfer.To {
			return fmt.Errorf("sender and recipient must be different")
		}

		if transfer.Amount == 0 {
			return fmt.Errorf("amount must be greater than zero")
		}

		senderBalance, err := loadBalance(transfer.From)
		if err != nil {
			return err
		}

		senderNonce, err := loadNonce(transfer.From)
		if err != nil {
			return err
		}

		if senderNonce != transfer.ExpectedNonce {
			return fmt.Errorf(
				"invalid nonce for %s: expected %d, got %d",
				transfer.From,
				senderNonce,
				transfer.ExpectedNonce,
			)
		}

		if senderBalance < transfer.Amount {
			return fmt.Errorf("insufficient balance")
		}

		recipientBalance, err := loadBalance(transfer.To)
		if err != nil {
			return err
		}

		if recipientBalance > ^uint64(0)-transfer.Amount {
			return fmt.Errorf("recipient balance overflow")
		}

		if senderNonce == ^uint64(0) {
			return fmt.Errorf("nonce overflow")
		}

		balances[transfer.From] = senderBalance - transfer.Amount
		balances[transfer.To] = recipientBalance + transfer.Amount
		nonces[transfer.From] = senderNonce + 1
	}

	entries := make([]storage.Entry, 0, len(balances)+len(nonces))

	for address, balance := range balances {
		entries = append(entries, storage.Entry{
			Key:   balanceKey(address),
			Value: encodeUint64(balance),
		})
	}

	for address, nonce := range nonces {
		entries = append(entries, storage.Entry{
			Key:   nonceKey(address),
			Value: encodeUint64(nonce),
		})
	}

	entries = append(entries, extraEntries...)
	return s.db.SetBatch(entries)
}
func (s *State) ApplyTransfers(transfers []TransferRequest) error {
	return s.ApplyTransfersWithEntries(transfers, nil)
}
