package staking

import (
	"context"
	"fmt"
	"time"

	abcitypes "github.com/cometbft/cometbft/abci/types"
	tmproto "github.com/cometbft/cometbft/proto/tendermint/crypto"
	"github.com/iPlatinum/bock/app/types"
	"go.uber.org/zap"
)

// ValidatorSet manages validator set updates for CometBFT
type ValidatorSet struct {
	staking *StakingModule
}

// NewValidatorSet creates a new validator set manager
func NewValidatorSet(staking *StakingModule) *ValidatorSet {
	return &ValidatorSet{
		staking: staking,
	}
}

// GetValidatorUpdates returns validator set updates for EndBlock
func (vs *ValidatorSet) GetValidatorUpdates(ctx context.Context) ([]abcitypes.ValidatorUpdate, error) {
	validators, err := vs.staking.GetBondedValidators(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get bonded validators: %w", err)
	}

	var updates []abcitypes.ValidatorUpdate
	for _, validator := range validators {
		update := abcitypes.ValidatorUpdate{
			PubKey: tmproto.PublicKey{
				Sum: &tmproto.PublicKey_Ed25519{Ed25519: validator.PubKey},
			},
			Power: validator.VotingPower,
		}
		updates = append(updates, update)
	}

	return updates, nil
}

// UpdateVotingPower updates voting power based on staked amount
func (vs *ValidatorSet) UpdateVotingPower(ctx context.Context, validator *types.Validator, stakedAmount uint64) {
	// Voting power is 1:1 with staked amount (in smallest units)
	validator.VotingPower = int64(stakedAmount)
}

// JailValidator jails a validator for misbehavior
func (vs *ValidatorSet) JailValidator(ctx context.Context, validator *types.Validator) error {
	validator.Jailed = true
	validator.VotingPower = 0

	if err := vs.staking.SetValidator(ctx, validator); err != nil {
		return fmt.Errorf("failed to jail validator: %w", err)
	}

	return nil
}

// UnjailValidator unjails a validator
func (vs *ValidatorSet) UnjailValidator(ctx context.Context, validator *types.Validator) error {
	validator.Jailed = false

	// Restore voting power based on current delegations
	totalDelegated, err := vs.getTotalDelegationsToValidator(ctx, validator.Address)
	if err != nil {
		return fmt.Errorf("failed to get delegations: %w", err)
	}

	vs.UpdateVotingPower(ctx, validator, totalDelegated)
	if err := vs.staking.SetValidator(ctx, validator); err != nil {
		return fmt.Errorf("failed to unjail validator: %w", err)
	}

	return nil
}

// BeginUnbonding starts the unbonding process for a validator
func (vs *ValidatorSet) BeginUnbonding(ctx context.Context, validator *types.Validator, unbondAmount uint64) error {
	validator.Unbonding = types.Unbonding{
		Height:    0,                                  // Will be set by caller with current block height
		Time:      time.Now().Add(7 * 24 * time.Hour), // 7 days unbonding period
		Amount:    unbondAmount,
		Completed: false,
	}

	// Reduce voting power during unbonding
	if validator.VotingPower > int64(unbondAmount) {
		validator.VotingPower -= int64(unbondAmount)
	} else {
		validator.VotingPower = 0
	}

	if err := vs.staking.SetValidator(ctx, validator); err != nil {
		return fmt.Errorf("failed to begin unbonding: %w", err)
	}

	return nil
}

// CompleteUnbonding completes the unbonding process
func (vs *ValidatorSet) CompleteUnbonding(ctx context.Context, validator *types.Validator) error {
	validator.Unbonding.Completed = true
	validator.Unbonding.Amount = 0

	if err := vs.staking.SetValidator(ctx, validator); err != nil {
		return fmt.Errorf("failed to complete unbonding: %w", err)
	}

	return nil
}

// getTotalDelegationsToValidator returns total amount delegated to a validator
func (vs *ValidatorSet) getTotalDelegationsToValidator(ctx context.Context, validatorAddr types.Address) (uint64, error) {
	var total uint64

	// Iterate through all delegations to this validator
	prefix := []byte(fmt.Sprintf("%s", types.DelegationPrefix))
	err := vs.staking.store.Iterate(ctx, prefix, func(key []byte, value []byte) bool {
		var delegation types.Delegation
		if err := delegation.UnmarshalBinary(value); err != nil {
			vs.staking.logger.Error("Failed to unmarshal delegation", zap.Error(err))
			return true // Continue iteration
		}

		if delegation.Validator == validatorAddr {
			total += delegation.Amount
		}
		return true
	})

	if err != nil {
		return 0, fmt.Errorf("failed to iterate delegations: %w", err)
	}

	return total, nil
}
