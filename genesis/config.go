package genesis

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	ChainID     string `json:"chain_id"`
	NativeDenom string `json:"native_denom"`
	Decimals    int    `json:"decimals"`
	FixedSupply string `json:"fixed_supply"`
	Consensus   string `json:"consensus"`

	MonetaryPolicy struct {
		Inflation          int    `json:"inflation"`
		MintStakingRewards bool   `json:"mint_staking_rewards"`
		ValidatorRewards   string `json:"validator_rewards"`
	} `json:"monetary_policy"`

	InitialValidators []json.RawMessage `json:"initial_validators"`

	Allocations []struct {
		Address string `json:"address"`
		Amount  string `json:"amount"`
	} `json:"allocations"`
}

func Load(path, expectedChainID string) (Config, map[string]uint64, string, error) {
	var cfg Config

	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, nil, "", fmt.Errorf("read genesis config: %w", err)
	}

	if err := json.Unmarshal(raw, &cfg); err != nil {
		return cfg, nil, "", fmt.Errorf("decode genesis config: %w", err)
	}

	if cfg.ChainID != expectedChainID {
		return cfg, nil, "", fmt.Errorf(
			"genesis chain_id %q does not match %q",
			cfg.ChainID,
			expectedChainID,
		)
	}

	if cfg.NativeDenom != "umingwe" || cfg.Decimals != 6 {
		return cfg, nil, "", fmt.Errorf(
			"unexpected native denomination or decimals",
		)
	}

	// MINGWE uses CometBFT as its consensus engine.
	// It does not use token-staking PoS or PoW mining.
	if cfg.Consensus != "cometbft" {
		return cfg, nil, "", fmt.Errorf(
			"unsupported consensus engine: %s",
			cfg.Consensus,
		)
	}

	if cfg.MonetaryPolicy.Inflation != 0 ||
		cfg.MonetaryPolicy.MintStakingRewards ||
		cfg.MonetaryPolicy.ValidatorRewards != "transaction_fees" {
		return cfg, nil, "", fmt.Errorf(
			"genesis monetary policy does not match MINGWE fixed-supply policy",
		)
	}

	if len(cfg.InitialValidators) != 0 {
		return cfg, nil, "", fmt.Errorf(
			"initial_validators must be empty for this development genesis",
		)
	}

	supply, err := strconv.ParseUint(cfg.FixedSupply, 10, 64)
	if err != nil || supply == 0 {
		return cfg, nil, "", fmt.Errorf("invalid fixed_supply")
	}

	allocations := make(map[string]uint64)
	var total uint64

	for _, allocation := range cfg.Allocations {
		address := strings.ToLower(strings.TrimSpace(allocation.Address))

		decoded, err := hex.DecodeString(address)
		if err != nil || len(decoded) != 20 {
			return cfg, nil, "", fmt.Errorf(
				"invalid allocation address: %s",
				allocation.Address,
			)
		}

		if _, exists := allocations[address]; exists {
			return cfg, nil, "", fmt.Errorf(
				"duplicate allocation address: %s",
				address,
			)
		}

		amount, err := strconv.ParseUint(allocation.Amount, 10, 64)
		if err != nil || amount == 0 {
			return cfg, nil, "", fmt.Errorf(
				"invalid allocation amount for %s",
				address,
			)
		}

		if total > math.MaxUint64-amount {
			return cfg, nil, "", fmt.Errorf(
				"allocation total overflow",
			)
		}

		total += amount
		allocations[address] = amount
	}

	if total > supply {
		return cfg, nil, "", fmt.Errorf(
			"allocation total exceeds fixed_supply",
		)
	}

	hash := sha256.Sum256(raw)

	return cfg, allocations, hex.EncodeToString(hash[:]), nil
}
