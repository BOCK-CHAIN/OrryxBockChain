package consensus

import (
	"errors"
	"sort"

	"github.com/iPlatinuum/Orryx/internal/types"
)

// Validator represents a staker active in consensus
type Validator struct {
	Address types.Address
	PubKey  []byte
	Power   uint64 // Influence on block production
	Stake   uint64 // Self-bonded tokens
}

type ValidatorSet struct {
	Validators map[string]*Validator // address string → struct
	Order      []string              // deterministic iteration order
}

// NewValidatorSet construct with an initial group
func NewValidatorSet(vals []*Validator) *ValidatorSet {
	vs := &ValidatorSet{
		Validators: make(map[string]*Validator),
	}
	for _, v := range vals {
		vs.Validators[v.Address.String()] = v
	}
	vs.recomputeOrder()
	return vs
}
func (vs *ValidatorSet) recomputeOrder() {
	vs.Order = vs.Order[:0]
	for addr := range vs.Validators {
		vs.Order = append(vs.Order, addr)
	}
	sort.Strings(vs.Order) // keep deterministic for round-robin/consensus
}

func (vs *ValidatorSet) Get(addr types.Address) (*Validator, bool) {
	v, ok := vs.Validators[addr.String()]
	return v, ok
}

// Add or increase stake of a validator (auto-joins if new)
func (vs *ValidatorSet) AddStake(addr types.Address, pubKey []byte, amount uint64) {
	key := addr.String()
	v, exists := vs.Validators[key]
	if exists {
		v.Stake += amount
		v.Power += amount
	} else {
		vs.Validators[key] = &Validator{
			Address: addr,
			PubKey:  pubKey,
			Stake:   amount,
			Power:   amount,
		}
	}
	vs.recomputeOrder()
}

// Slash stake (for misbehavior)
func (vs *ValidatorSet) Slash(addr types.Address, penalty uint64) error {
	key := addr.String()
	v, ok := vs.Validators[key]
	if !ok {
		return errors.New("validator not found")
	}
	if penalty > v.Stake {
		v.Stake = 0
		v.Power = 0
	} else {
		v.Stake -= penalty
		v.Power -= penalty
	}
	if v.Stake == 0 {
		delete(vs.Validators, key)
	}
	vs.recomputeOrder()
	return nil
}

// Remove completely (unbond)
func (vs *ValidatorSet) Remove(addr types.Address) {
	delete(vs.Validators, addr.String())
	vs.recomputeOrder()
}

// Round-robin proposer for next block.
func (vs *ValidatorSet) Proposer(height uint64) *Validator {
	n := uint64(len(vs.Order))
	if n == 0 {
		return nil
	}
	index := height % n
	return vs.Validators[vs.Order[index]]
}
