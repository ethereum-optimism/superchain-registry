package manage

import (
	"encoding/json"
	"math/big"
	"testing"

	opgenesis "github.com/ethereum-optimism/optimism/op-core/genesis"
	"github.com/ethereum-optimism/superchain-registry/ops/internal/config"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/stretchr/testify/require"
)

func TestValidateGenesisIntegrity(t *testing.T) {
	t.Run("validates genesis successfully", func(t *testing.T) {
		t.Parallel()

		cfg, err := ReadChainConfig("testdata", "sepolia", "testchain")
		require.NoError(t, err)

		genesis, err := ReadSuperchainGenesis("testdata", "sepolia", "testchain")
		require.NoError(t, err)

		err = ValidateGenesisIntegrity(cfg, genesis)
		require.NoError(t, err)
	})

	type testCase struct {
		name    string
		mutator func(*opgenesis.Genesis, *config.Chain)
	}

	tests := []testCase{
		{
			name: "fails when the hash is wrong in the config",
			mutator: func(_ *opgenesis.Genesis, c *config.Chain) {
				c.Genesis.L2.Hash = common.HexToHash("0x1234")
			},
		},
		{
			name: "fails when timestamp is modified",
			mutator: func(g *opgenesis.Genesis, _ *config.Chain) {
				g.Timestamp++
			},
		},
		{
			name: "fails when nonce is modified",
			mutator: func(g *opgenesis.Genesis, _ *config.Chain) {
				g.Nonce++
			},
		},
		{
			name: "fails when extradata is modified",
			mutator: func(g *opgenesis.Genesis, _ *config.Chain) {
				g.ExtraData = append(g.ExtraData, byte(0x00))
			},
		},
		{
			name: "fails when gas limit is modified",
			mutator: func(g *opgenesis.Genesis, _ *config.Chain) {
				g.GasLimit++
			},
		},
		{
			name: "fails when base fee is modified",
			mutator: func(g *opgenesis.Genesis, _ *config.Chain) {
				g.BaseFee.Add(g.BaseFee, common.Big1)
			},
		},
		{
			name: "fails when blob gas parameters are modified",
			mutator: func(g *opgenesis.Genesis, _ *config.Chain) {
				g.ExcessBlobGas = new(uint64)
				*g.ExcessBlobGas = 1
			},
		},
		{
			name: "fails when alloc is modified",
			mutator: func(g *opgenesis.Genesis, _ *config.Chain) {
				g.Alloc[common.Address{0x42}] = types.Account{Balance: big.NewInt(1)}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg, err := ReadChainConfig("testdata", "sepolia", "testchain")
			require.NoError(t, err)

			genesisJSON, err := ReadSuperchainGenesis("testdata", "sepolia", "testchain")
			require.NoError(t, err)
			var genesis opgenesis.Genesis
			require.NoError(t, json.Unmarshal(genesisJSON, &genesis))

			tt.mutator(&genesis, cfg)
			genesisJSON, err = json.Marshal(&genesis)
			require.NoError(t, err)

			err = ValidateGenesisIntegrity(cfg, genesisJSON)
			require.Error(t, err)
			require.ErrorContains(t, err, "genesis hash mismatch")
		})
	}
}

func TestValidateGenesisIntegrityStateHash(t *testing.T) {
	// The whitechain fixture is Whitechain Mainnet: its genesis is L2 block 50961390, with Isthmus
	// active, and gives its state root instead of its state (empty alloc plus stateHash and
	// withdrawalsRoot).
	readGenesis := func(t *testing.T) (*config.Chain, map[string]any) {
		cfg, err := ReadChainConfig("testdata", "mainnet", "whitechain")
		require.NoError(t, err)
		genesisJSON, err := ReadSuperchainGenesis("testdata", "mainnet", "whitechain")
		require.NoError(t, err)
		var fields map[string]any
		require.NoError(t, json.Unmarshal(genesisJSON, &fields))
		return cfg, fields
	}
	validate := func(t *testing.T, cfg *config.Chain, fields map[string]any) error {
		genesisJSON, err := json.Marshal(fields)
		require.NoError(t, err)
		return ValidateGenesisIntegrity(cfg, genesisJSON)
	}

	t.Run("validates a genesis with a stateHash successfully", func(t *testing.T) {
		t.Parallel()
		cfg, fields := readGenesis(t)
		require.NoError(t, validate(t, cfg, fields))
	})

	type testCase struct {
		name    string
		mutator func(map[string]any, *config.Chain)
		errMsg  string
	}
	tests := []testCase{
		{
			name:    "fails when stateHash is modified",
			mutator: func(f map[string]any, _ *config.Chain) { f["stateHash"] = common.Hash{0x01}.Hex() },
			errMsg:  "genesis hash mismatch",
		},
		{
			name:    "fails when withdrawalsRoot is modified",
			mutator: func(f map[string]any, _ *config.Chain) { f["withdrawalsRoot"] = common.Hash{0x01}.Hex() },
			errMsg:  "genesis hash mismatch",
		},
		{
			name:    "fails when timestamp is modified",
			mutator: func(f map[string]any, _ *config.Chain) { f["timestamp"] = "0x1" },
			errMsg:  "genesis hash mismatch",
		},
		{
			name:    "fails when extradata is modified",
			mutator: func(f map[string]any, _ *config.Chain) { f["extraData"] = "0x00" },
			errMsg:  "genesis hash mismatch",
		},
		{
			name:    "fails when the hash is wrong in the config",
			mutator: func(_ map[string]any, c *config.Chain) { c.Genesis.L2.Hash = common.HexToHash("0x1234") },
			errMsg:  "genesis hash mismatch",
		},
		{
			name:    "fails when withdrawalsRoot is missing under Isthmus",
			mutator: func(f map[string]any, _ *config.Chain) { delete(f, "withdrawalsRoot") },
			errMsg:  "missing withdrawalsRoot",
		},
		{
			name: "fails when alloc is not empty",
			mutator: func(f map[string]any, _ *config.Chain) {
				f["alloc"] = map[string]any{"4200000000000000000000000000000000000042": map[string]any{"balance": "0x1"}}
			},
			errMsg: "non-empty alloc",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg, fields := readGenesis(t)
			tt.mutator(fields, cfg)
			err := validate(t, cfg, fields)
			require.Error(t, err)
			require.ErrorContains(t, err, tt.errMsg)
		})
	}

	t.Run("treats a null stateHash as absent", func(t *testing.T) {
		t.Parallel()
		cfg, err := ReadChainConfig("testdata", "sepolia", "testchain")
		require.NoError(t, err)
		genesisJSON, err := ReadSuperchainGenesis("testdata", "sepolia", "testchain")
		require.NoError(t, err)
		var fields map[string]any
		require.NoError(t, json.Unmarshal(genesisJSON, &fields))
		fields["stateHash"] = nil
		require.NoError(t, validate(t, cfg, fields))
	})

	t.Run("validates a pre-Isthmus genesis with a stateHash and rejects its withdrawalsRoot", func(t *testing.T) {
		t.Parallel()
		// Replace testchain's alloc (pre-Isthmus) with its state root.
		cfg, err := ReadChainConfig("testdata", "sepolia", "testchain")
		require.NoError(t, err)
		genesisJSON, err := ReadSuperchainGenesis("testdata", "sepolia", "testchain")
		require.NoError(t, err)

		var genesis opgenesis.Genesis
		require.NoError(t, json.Unmarshal(genesisJSON, &genesis))
		genesis.Config, err = opChainConfig(cfg)
		require.NoError(t, err)
		stateRoot := genesis.ToBlock().Root()

		var fields map[string]any
		require.NoError(t, json.Unmarshal(genesisJSON, &fields))
		fields["alloc"] = map[string]any{}
		fields["stateHash"] = stateRoot.Hex()
		require.NoError(t, validate(t, cfg, fields))

		fields["withdrawalsRoot"] = common.Hash{0x01}.Hex()
		err = validate(t, cfg, fields)
		require.ErrorContains(t, err, "only used when Isthmus is active")
	})
}
