package genesis

import (
	"github.com/mingwe-chain/mingwe/internal/block"
	chainpkg "github.com/mingwe-chain/mingwe/internal/chain"
	"github.com/mingwe-chain/mingwe/internal/state"
)

func Initialize(config *Config, chain *chainpkg.Chain) error {
	if err := config.Validate(); err != nil {
		return err
	}

	balances := make([]state.GenesisBalance, 0, len(config.InitialBalances))

	for _, balance := range config.InitialBalances {
		balances = append(balances, state.GenesisBalance{
			Address: balance.Address,
			Amount:  balance.Amount,
		})
	}

	genesisBlock := block.Block{
		Header: block.Header{
			ChainID:   config.ChainID,
			Height:    1,
			Timestamp: config.GenesisTime,
		},
	}

	return chain.InitializeGenesisWithBalances(
		genesisBlock,
		balances,
	)
}
