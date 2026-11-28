package block

import "testing"

func TestBlockHashAndValidation(t *testing.T) {
	block := &Block{
		Header: Header{
			Height:       1,
			PreviousHash: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			Timestamp:    1000,
		},
	}

	hash, err := block.CalculateHash()
	if err != nil {
		t.Fatal(err)
	}

	block.Hash = hash

	if err := block.Validate(); err != nil {
		t.Fatalf("valid block rejected: %v", err)
	}
}

func TestTamperedBlockRejected(t *testing.T) {
	block := &Block{
		Header: Header{
			Height:       1,
			PreviousHash: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			Timestamp:    1000,
		},
	}

	hash, err := block.CalculateHash()
	if err != nil {
		t.Fatal(err)
	}

	block.Hash = hash
	block.Header.Timestamp = 2000

	if err := block.Validate(); err == nil {
		t.Fatal("tampered block was accepted")
	}
}

func TestGenesisBlock(t *testing.T) {
	block := &Block{
		Header: Header{
			Height:    0,
			Timestamp: 1000,
		},
	}

	hash, err := block.CalculateHash()
	if err != nil {
		t.Fatal(err)
	}

	block.Hash = hash

	if err := block.Validate(); err != nil {
		t.Fatalf("genesis block rejected: %v", err)
	}
}
