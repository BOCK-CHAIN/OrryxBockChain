package types

import (
	"encoding/json"
	"fmt"
	"time"
)

// Staking parameters and constants
const (
	MinStakeAmount   uint64 = 1000000 // 1M tokens minimum stake
	UnbondingPeriod  int64  = 10000   // blocks (~2 days at 5s blocks)
	MaxValidators    int    = 100     // maximum number of validators
	SlashingFraction uint64 = 500     // 5% slashing for double-signing
	JailPeriod       int64  = 1000    // blocks jailed for misbehavior
)

// StakingState represents the global staking state
type StakingState struct {
	TotalStaked    uint64    `json:"total_staked"`
	TotalRewards   uint64    `json:"total_rewards"`
	LastRewardTime time.Time `json:"last_reward_time"`
	Params         Params    `json:"params"`
}

// Params contains staking parameters
type Params struct {
	MinStakeAmount   uint64 `json:"min_stake_amount"`
	UnbondingPeriod  int64  `json:"unbonding_period"`
	MaxValidators    int    `json:"max_validators"`
	SlashingFraction uint64 `json:"slashing_fraction"`
	JailPeriod       int64  `json:"jail_period"`
}

// DefaultParams returns default staking parameters
func DefaultParams() Params {
	return Params{
		MinStakeAmount:   MinStakeAmount,
		UnbondingPeriod:  UnbondingPeriod,
		MaxValidators:    MaxValidators,
		SlashingFraction: SlashingFraction,
		JailPeriod:       JailPeriod,
	}
}

// Delegation represents a stake delegation
type Delegation struct {
	Delegator Address `json:"delegator"`
	Validator Address `json:"validator"`
	Amount    uint64  `json:"amount"`
	Rewards   uint64  `json:"rewards"`
}

// NewDelegation creates a new delegation
func NewDelegation(delegator, validator Address, amount uint64) *Delegation {
	return &Delegation{
		Delegator: delegator,
		Validator: validator,
		Amount:    amount,
		Rewards:   0,
	}
}

// Validate validates delegation parameters
func (d *Delegation) Validate() error {
	if d.Delegator == (Address{}) {
		return fmt.Errorf("delegator address cannot be empty")
	}
	if d.Validator == (Address{}) {
		return fmt.Errorf("validator address cannot be empty")
	}
	if d.Amount < MinStakeAmount {
		return fmt.Errorf("delegation amount below minimum")
	}
	return nil
}

// MarshalBinary implements binary marshaling for storage
func (d *Delegation) MarshalBinary() ([]byte, error) {
	return json.Marshal(d)
}

// UnmarshalBinary implements binary unmarshaling for storage
func (d *Delegation) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, d)
}

// Staking storage keys
const (
	StakingStateKey  = "staking:state"
	ValidatorPrefix  = "validator:"
	DelegationPrefix = "delegation:"
	UnbondingPrefix  = "unbonding:"
)

// ValidatorKey returns the storage key for a validator
func ValidatorKey(addr Address) []byte {
	return []byte(fmt.Sprintf("%s%s", ValidatorPrefix, addr.String()))
}

// DelegationKey returns the storage key for a delegation
func DelegationKey(delegator, validator Address) []byte {
	return []byte(fmt.Sprintf("%s%s:%s", DelegationPrefix, delegator.String(), validator.String()))
}

// UnbondingKey returns the storage key for unbonding
func UnbondingKey(validator Address) []byte {
	return []byte(fmt.Sprintf("%s%s", UnbondingPrefix, validator.String()))
}
