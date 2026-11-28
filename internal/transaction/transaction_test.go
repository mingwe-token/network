package transaction

import "testing"

func TestValidateBasic(t *testing.T) {
	tx := Transaction{
		ChainID:   "mingwe-dev-1",
		Sender:    "mingwe1sender",
		Recipient: "mingwe1receiver",
		Amount:    100,
		Nonce:     0,
	}

	if err := tx.ValidateBasic("mingwe-dev-1"); err != nil {
		t.Fatalf("valid transaction rejected: %v", err)
	}

	if err := tx.ValidateBasic("mingwe-other-1"); err == nil {
		t.Error("expected wrong chain ID error")
	}

	invalidAmount := tx
	invalidAmount.Amount = 0
	if err := invalidAmount.ValidateBasic("mingwe-dev-1"); err == nil {
		t.Error("expected zero amount error")
	}

	invalidRecipient := tx
	invalidRecipient.Recipient = invalidRecipient.Sender
	if err := invalidRecipient.ValidateBasic("mingwe-dev-1"); err == nil {
		t.Error("expected same sender and recipient error")
	}
}
