package staking

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/iPlatinum/bock/app/storage"
	"github.com/iPlatinum/bock/app/types"
	"go.uber.org/zap"
)

// StakingModule handles all staking operations
type StakingModule struct {
	store  storage.Store
	logger *zap.Logger
}

// NewStakingModule creates a new staking module
func NewStakingModule(store storage.Store, logger *zap.Logger) *StakingModule {
	return &StakingModule{
		store:  store,
		logger: logger,
	}
}

// Initialize initializes the staking module
func (sm *StakingModule) Initialize(ctx context.Context) error {
	// Check if staking state already exists
	exists, err := sm.store.Has(ctx, []byte(types.StakingStateKey))
	if err != nil && err != storage.ErrNotFound {
		return fmt.Errorf("failed to check staking state: %w", err)
	}

	if !exists {
		initialState := types.StakingState{
			TotalStaked:    0,
			TotalRewards:   0,
			LastRewardTime: time.Now(),
			Params:         types.DefaultParams(),
		}

		stateBytes, err := json.Marshal(initialState)
		if err != nil {
			return fmt.Errorf("failed to marshal staking state: %w", err)
		}

		if err := sm.store.Set(ctx, []byte(types.StakingStateKey), stateBytes); err != nil {
			return fmt.Errorf("failed to set staking state: %w", err)
		}

		sm.logger.Info("Initialized staking module")
	}

	return nil
}

// GetStakingState returns the current staking state
func (sm *StakingModule) GetStakingState(ctx context.Context) (*types.StakingState, error) {
	stateBytes, err := sm.store.Get(ctx, []byte(types.StakingStateKey))
	if err != nil {
		return nil, fmt.Errorf("failed to get staking state: %w", err)
	}

	var state types.StakingState
	// Corrected line: Call UnmarshalBinary on the address of the variable.
	if err := json.Unmarshal(stateBytes, &state); err != nil {
		return nil, fmt.Errorf("failed to unmarshal staking state: %w", err)
	}

	return &state, nil
}

// UpdateStakingState updates the staking state
func (sm *StakingModule) UpdateStakingState(ctx context.Context, state *types.StakingState) error {
	stateBytes, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("failed to marshal staking state: %w", err)
	}

	if err := sm.store.Set(ctx, []byte(types.StakingStateKey), stateBytes); err != nil {
		return fmt.Errorf("failed to update staking state: %w", err)
	}

	return nil
}

// GetValidator returns a validator by address
func (sm *StakingModule) GetValidator(ctx context.Context, addr types.Address) (*types.Validator, error) {
	validatorKey := types.ValidatorKey(addr)
	validatorBytes, err := sm.store.Get(ctx, validatorKey)
	if err != nil {
		if err == storage.ErrNotFound {
			return nil, types.ErrValidatorNotFound
		}
		return nil, fmt.Errorf("failed to get validator: %w", err)
	}

	var validator types.Validator
	// Corrected line: Call UnmarshalBinary on the address of the variable.
	if err := (&validator).UnmarshalBinary(validatorBytes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal validator: %w", err)
	}

	return &validator, nil
}

// SetValidator saves a validator to storage
func (sm *StakingModule) SetValidator(ctx context.Context, validator *types.Validator) error {
	if err := validator.Validate(); err != nil {
		return fmt.Errorf("invalid validator: %w", err)
	}

	validatorBytes, err := validator.MarshalBinary()
	if err != nil {
		return fmt.Errorf("failed to marshal validator: %w", err)
	}

	validatorKey := types.ValidatorKey(validator.Address)
	if err := sm.store.Set(ctx, validatorKey, validatorBytes); err != nil {
		return fmt.Errorf("failed to set validator: %w", err)
	}

	return nil
}

// GetAllValidators returns all validators
func (sm *StakingModule) GetAllValidators(ctx context.Context) ([]*types.Validator, error) {
	var validators []*types.Validator

	err := sm.store.Iterate(ctx, []byte(types.ValidatorPrefix), func(key []byte, value []byte) bool {
		var validator types.Validator
		// Corrected line: Call UnmarshalBinary on the address of the variable.
		if err := (&validator).UnmarshalBinary(value); err != nil {
			sm.logger.Error("Failed to unmarshal validator", zap.Error(err))
			return true // Continue iteration
		}
		validators = append(validators, &validator)
		return true
	})

	if err != nil {
		return nil, fmt.Errorf("failed to iterate validators: %w", err)
	}

	return validators, nil
}

// GetBondedValidators returns all bonded validators
func (sm *StakingModule) GetBondedValidators(ctx context.Context) ([]*types.Validator, error) {
	allValidators, err := sm.GetAllValidators(ctx)
	if err != nil {
		return nil, err
	}

	var bondedValidators []*types.Validator
	for _, validator := range allValidators {
		if validator.IsBonded() {
			bondedValidators = append(bondedValidators, validator)
		}
	}

	return bondedValidators, nil
}

// GetTopValidators returns the top N validators by voting power
func (sm *StakingModule) GetTopValidators(ctx context.Context, limit int) ([]*types.Validator, error) {
	validators, err := sm.GetBondedValidators(ctx)
	if err != nil {
		return nil, err
	}

	// Sort by voting power (descending)
	sort.Slice(validators, func(i, j int) bool {
		return validators[i].VotingPower > validators[j].VotingPower
	})

	if len(validators) > limit {
		validators = validators[:limit]
	}

	return validators, nil
}

// GetDelegation returns a delegation
func (sm *StakingModule) GetDelegation(ctx context.Context, delegator, validator types.Address) (*types.Delegation, error) {
	delegationKey := types.DelegationKey(delegator, validator)
	delegationBytes, err := sm.store.Get(ctx, delegationKey)
	if err != nil {
		if err == storage.ErrNotFound {
			return nil, nil // Delegation doesn't exist
		}
		return nil, fmt.Errorf("failed to get delegation: %w", err)
	}

	var delegation types.Delegation
	// Corrected line: Call UnmarshalBinary on the address of the variable.
	if err := (&delegation).UnmarshalBinary(delegationBytes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal delegation: %w", err)
	}

	return &delegation, nil
}

// SetDelegation saves a delegation to storage
func (sm *StakingModule) SetDelegation(ctx context.Context, delegation *types.Delegation) error {
	if err := delegation.Validate(); err != nil {
		return fmt.Errorf("invalid delegation: %w", err)
	}

	delegationBytes, err := delegation.MarshalBinary()
	if err != nil {
		return fmt.Errorf("failed to marshal delegation: %w", err)
	}

	delegationKey := types.DelegationKey(delegation.Delegator, delegation.Validator)
	if err := sm.store.Set(ctx, delegationKey, delegationBytes); err != nil {
		return fmt.Errorf("failed to set delegation: %w", err)
	}

	return nil
}

// RemoveDelegation removes a delegation from storage
func (sm *StakingModule) RemoveDelegation(ctx context.Context, delegator, validator types.Address) error {
	delegationKey := types.DelegationKey(delegator, validator)
	if err := sm.store.Delete(ctx, delegationKey); err != nil && err != storage.ErrNotFound {
		return fmt.Errorf("failed to delete delegation: %w", err)
	}
	return nil
}
