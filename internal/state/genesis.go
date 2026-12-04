package state

import (
	"errors"
	"fmt"
	"math"

	"github.com/mingwe-chain/mingwe/internal/storage"
)

type GenesisBalance struct {
	Address string
	Amount  uint64
}

func GenesisEntries(balances []GenesisBalance) ([]storage.Entry, error) {
	entries := make([]storage.Entry, 0, len(balances))
	seen := make(map[string]struct{})

	var total uint64

	for _, balance := range balances {
		if balance.Address == "" {
			return nil, errors.New("genesis address is required")
		}

		if balance.Amount == 0 {
			return nil, errors.New("genesis amount must be greater than zero")
		}

		if _, exists := seen[balance.Address]; exists {
			return nil, fmt.Errorf("duplicate genesis address: %s", balance.Address)
		}
		seen[balance.Address] = struct{}{}

		if total > math.MaxUint64-balance.Amount {
			return nil, errors.New("genesis supply overflow")
		}
		total += balance.Amount

		entries = append(entries, storage.Entry{
			Key:   balanceKey(balance.Address),
			Value: encodeUint64(balance.Amount),
		})
	}

	return entries, nil
}
