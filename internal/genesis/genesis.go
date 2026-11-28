package genesis

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Balance struct {
	Address string `json:"address"`
	Amount  uint64 `json:"amount"`
}

type Config struct {
	ChainID         string    `json:"chain_id"`
	ChainName       string    `json:"chain_name"`
	NativeDenom     string    `json:"native_denom"`
	Decimals        uint8     `json:"decimals"`
	TotalSupply     uint64    `json:"total_supply"`
	GenesisTime     int64     `json:"genesis_time"`
	InitialBalances []Balance `json:"initial_balances"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("invalid genesis JSON: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *Config) Validate() error {
	if strings.TrimSpace(c.ChainID) == "" {
		return errors.New("genesis chain_id is required")
	}

	if strings.TrimSpace(c.ChainName) == "" {
		return errors.New("genesis chain_name is required")
	}

	if strings.TrimSpace(c.NativeDenom) == "" {
		return errors.New("genesis native_denom is required")
	}

	if c.Decimals != 6 {
		return errors.New("MINGWE native coin must use 6 decimals")
	}

	if c.GenesisTime < 0 {
		return errors.New("genesis_time cannot be negative")
	}

	seen := make(map[string]bool)

	for _, balance := range c.InitialBalances {
		if strings.TrimSpace(balance.Address) == "" {
			return errors.New("genesis balance address is required")
		}

		if balance.Amount == 0 {
			return errors.New("genesis balance amount must be greater than zero")
		}

		if seen[balance.Address] {
			return fmt.Errorf("duplicate genesis address: %s", balance.Address)
		}

		seen[balance.Address] = true
	}

	total, err := c.TotalInitialBalance()
	if err != nil {
		return err
	}

	if c.TotalSupply > 0 && total > c.TotalSupply {
		return fmt.Errorf(
			"genesis allocation %d exceeds total supply %d",
			total,
			c.TotalSupply,
		)
	}

	return nil
}

func (c *Config) TotalInitialBalance() (uint64, error) {
	var total uint64

	for _, balance := range c.InitialBalances {
		if total > ^uint64(0)-balance.Amount {
			return 0, errors.New("genesis allocation total overflow")
		}

		total += balance.Amount
	}

	return total, nil
}
