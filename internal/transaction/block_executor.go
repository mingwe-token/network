package transaction

import (
	"github.com/mingwe-chain/mingwe/internal/state"
)

func ExecuteTransactions(
	st *state.State,
	txs []Transaction,
	expectedChainID string,
) error {
	transfers := make([]state.TransferRequest, 0, len(txs))

	for _, tx := range txs {
		if err := tx.ValidateBasic(expectedChainID); err != nil {
			return err
		}

		if !tx.VerifySender() {
			return ErrInvalidSignature
		}

		transfers = append(transfers, state.TransferRequest{
			From:          tx.Sender,
			To:            tx.Recipient,
			Amount:        tx.Amount,
			ExpectedNonce: tx.Nonce,
		})
	}

	return st.ApplyTransfers(transfers)
}
