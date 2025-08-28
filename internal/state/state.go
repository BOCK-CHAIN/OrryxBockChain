package state

import (
	"sync"

	"github.com/iPlatinuum/Orryx/internal/types"
)

// Account represents a user or contract account with balance and nonce
type Account struct {
	Address []byte
	Balance uint64
	Nonce   uint64
}

// State manages the global blockchain state (accounts)
type State struct {
	mtx       sync.RWMutex
	accounts  map[string]*Account // map of address string → Account
	tipHeight uint64
	tipHash   types.Hash
}

// NewState creates a new in-memory state instance
func NewState() *State {
	return &State{
		accounts: make(map[string]*Account),
	}
}

// GetAccount retrieves the account by address
func (s *State) GetAccount(addr []byte) *Account {
	s.mtx.RLock()
	defer s.mtx.RUnlock()
	return s.accounts[string(addr)]
}

// SetAccount sets or updates the account in the state
func (s *State) SetAccount(acc *Account) {
	s.mtx.Lock()
	defer s.mtx.Unlock()
	s.accounts[string(acc.Address)] = acc
}

// UpdateBalance modifies the balance of an account by 'amount' (can be negative)
// Returns error if balance would go below zero
func (s *State) UpdateBalance(addr []byte, amount int64) error {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	acc, exists := s.accounts[string(addr)]
	if !exists {
		// Create new account if increasing balance
		if amount < 0 {
			return ErrInsufficientBalance
		}
		acc = &Account{
			Address: addr,
			Balance: 0,
			Nonce:   0,
		}
		s.accounts[string(addr)] = acc
	}

	newBalance := int64(acc.Balance) + amount
	if newBalance < 0 {
		return ErrInsufficientBalance
	}

	acc.Balance = uint64(newBalance)
	return nil
}

// IncrementNonce increases the nonce for an account
func (s *State) IncrementNonce(addr []byte) {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	acc, exists := s.accounts[string(addr)]
	if !exists {
		acc = &Account{
			Address: addr,
			Balance: 0,
			Nonce:   0,
		}
		s.accounts[string(addr)] = acc
	}
	acc.Nonce++
}

var ErrInsufficientBalance = &StateError{"insufficient balance"}

type StateError struct {
	Msg string
}

func (e *StateError) Error() string {
	return e.Msg
}

// ApplyTx applies a single transaction to the state, updating balances and nonces.
func (s *State) ApplyTx(tx *types.Tx) error {
	s.mtx.Lock()
	defer s.mtx.Unlock()

	// Get sender account
	from := s.accounts[string(tx.From[:])]
	if from == nil {
		return &StateError{"sender account not found"}
	}

	// Get or create recipient account
	to := s.accounts[string(tx.To[:])]
	if to == nil {
		to = &Account{
			Address: tx.To[:],
			Balance: 0,
			Nonce:   0,
		}
		s.accounts[string(tx.To[:])] = to
	}

	// Nonce check
	if tx.Nonce != from.Nonce {
		return &StateError{"invalid nonce"}
	}

	// Balance check
	totalCost := int64(tx.Amount) + int64(tx.Fee)
	if int64(from.Balance) < totalCost {
		return ErrInsufficientBalance
	}

	// Apply transaction: deduct from sender, add to recipient, pay fee (fee is burned here, can be given to miner/validator)
	from.Balance -= uint64(totalCost)
	to.Balance += tx.Amount
	from.Nonce++

	return nil
}
