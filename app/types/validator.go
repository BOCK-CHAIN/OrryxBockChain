package types

import (
	"encoding/json"
	"fmt"
	"time"

	abcitypes "github.com/cometbft/cometbft/abci/types"
	tmproto "github.com/cometbft/cometbft/proto/tendermint/crypto"
)

// Validator represents a blockchain validator
type Validator struct {
	Address     Address   `json:"address"`
	PubKey      []byte    `json:"pub_key"`      // ed25519 public key (32 bytes)
	VotingPower int64     `json:"voting_power"` // voting power = staked amount
	Commission  uint64    `json:"commission"`   // commission rate (0-10000 for 0.00% - 100.00%)
	Jailed      bool      `json:"jailed"`       // whether validator is jailed
	Unbonding   Unbonding `json:"unbonding"`    // unbonding information
}

// Unbonding represents validator unbonding information
type Unbonding struct {
	Height    int64     `json:"height"`    // height when unbonding started
	Time      time.Time `json:"time"`      // time when unbonding completes
	Amount    uint64    `json:"amount"`    // amount being unbonded
	Completed bool      `json:"completed"` // whether unbonding is complete
}

// NewValidator creates a new validator
func NewValidator(addr Address, pubKey []byte) *Validator {
	return &Validator{
		Address:     addr,
		PubKey:      pubKey,
		VotingPower: 0,
		Commission:  1000, // 10% default commission
		Jailed:      false,
		Unbonding:   Unbonding{},
	}
}

// Validate validates validator information
func (v *Validator) Validate() error {
	if v.Address == (Address{}) {
		return fmt.Errorf("validator address cannot be empty")
	}
	if len(v.PubKey) != 32 { // ed25519 public key size
		return fmt.Errorf("invalid public key size")
	}
	if v.Commission > 10000 {
		return fmt.Errorf("commission cannot exceed 10000 (100.00%%)")
	}
	return nil
}

// IsBonded checks if validator is bonded
func (v *Validator) IsBonded() bool {
	return v.VotingPower > 0 && !v.Jailed && !v.Unbonding.Completed
}

// IsUnbonding checks if validator is unbonding
func (v *Validator) IsUnbonding() bool {
	return !v.Unbonding.Completed && v.Unbonding.Height > 0
}

// MarshalBinary implements binary marshaling for storage
func (v *Validator) MarshalBinary() ([]byte, error) {
	return json.Marshal(v)
}

// UnmarshalBinary implements binary unmarshaling for storage
func (v *Validator) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, v)
}

// ValidatorUpdate represents a validator set update
type ValidatorUpdate struct {
	PubKey []byte `json:"pub_key"`
	Power  int64  `json:"power"`
}

// ToABCI converts to CometBFT validator update format
func (vu *ValidatorUpdate) ToABCI() abcitypes.ValidatorUpdate {
	return abcitypes.ValidatorUpdate{
		PubKey: tmproto.PublicKey{
			Sum: &tmproto.PublicKey_Ed25519{Ed25519: vu.PubKey},
		},
		Power: vu.Power,
	}
}
