package transaction

import (
	"errors"

	"github.com/mingwe-chain/mingwe/internal/state"
)

var ErrInvalidSignature = errors.New("invalid transaction signature")

func ExecuteTransaction(
	st *state.State,
	tx Transaction,
	expectedChainID string,
) error {
	if err := tx.ValidateBasic(expectedChainID); err != nil {
		return err
	}

	if !tx.VerifySender() {
		return ErrInvalidSignature
	}

	return st.Transfer(
		tx.Sender,
		tx.Recipient,
		tx.Amount,
		tx.Nonce,
	)
}
