package transaction

import "fmt"

type Transaction struct {
	ChainID   string `json:"chain_id"`
	Sender    string `json:"sender"`
	Recipient string `json:"recipient"`
	Amount    uint64 `json:"amount"`
	Nonce     uint64 `json:"nonce"`
	PublicKey []byte `json:"public_key,omitempty"`
	Signature []byte `json:"signature,omitempty"`
}

func (tx Transaction) ValidateBasic(expectedChainID string) error {
	if tx.ChainID == "" {
		return fmt.Errorf("chain ID cannot be empty")
	}
	if tx.ChainID != expectedChainID {
		return fmt.Errorf("wrong chain ID")
	}
	if tx.Sender == "" {
		return fmt.Errorf("sender cannot be empty")
	}
	if tx.Recipient == "" {
		return fmt.Errorf("recipient cannot be empty")
	}
	if tx.Sender == tx.Recipient {
		return fmt.Errorf("sender and recipient must be different")
	}
	if tx.Amount == 0 {
		return fmt.Errorf("amount must be greater than zero")
	}

	return nil
}
