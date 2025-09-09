package types

import (
	"encoding/json"
	"fmt"
)

// State represents the application state
type State struct {
	ChainID     string `json:"chain_id"`
	BlockHeight int64  `json:"block_height"`
	AppHash     []byte `json:"app_hash"`
}

// NewState creates a new initial state
func NewState(chainID string) *State {
	return &State{
		ChainID:     chainID,
		BlockHeight: 0,
		AppHash:     []byte{},
	}
}

// Update advances the state to the next block
func (s *State) Update(blockHeight int64, appHash []byte) {
	s.BlockHeight = blockHeight
	s.AppHash = appHash
}

// MarshalBinary implements binary marshaling for storage
func (s *State) MarshalBinary() ([]byte, error) {
	return json.Marshal(s)
}

// UnmarshalBinary implements binary unmarshaling for storage
func (s *State) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, s)
}

// StateKeys defines the key names for state storage
const (
	StateKey       = "state"
	AccountPrefix  = "acc:"
	SequenceKey    = "sequence"
	MaxAccountSize = 1024 * 1024 // 1MB max account size
)

// AccountKey returns the storage key for an account
func AccountKey(addr Address) []byte {
	return []byte(fmt.Sprintf("%s%s", AccountPrefix, addr.String()))
}

// IsAccountKey checks if a key is an account key
func IsAccountKey(key []byte) bool {
	return len(key) > len(AccountPrefix) && string(key[:len(AccountPrefix)]) == AccountPrefix
}

// AddressFromAccountKey extracts address from account key
func AddressFromAccountKey(key []byte) (Address, error) {
	if !IsAccountKey(key) {
		return Address{}, fmt.Errorf("not an account key")
	}
	addrStr := string(key[len(AccountPrefix):])
	return AddressFromString(addrStr)
}
