package types

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// Address represents a 20-byte account address
type Address [20]byte

// String returns the hex string representation of the address
func (a Address) String() string {
	return hex.EncodeToString(a[:])
}

// Bytes returns the byte slice representation of the address
func (a Address) Bytes() []byte {
	return a[:]
}

// AddressFromBytes creates an Address from a byte slice
func AddressFromBytes(b []byte) (Address, error) {
	if len(b) != 20 {
		return Address{}, fmt.Errorf("invalid address length: expected 20, got %d", len(b))
	}
	var addr Address
	copy(addr[:], b)
	return addr, nil
}

// AddressFromString creates an Address from a hex string
func AddressFromString(s string) (Address, error) {
	b, err := hex.DecodeString(s)
	if err != nil {
		return Address{}, fmt.Errorf("invalid hex string: %w", err)
	}
	return AddressFromBytes(b)
}

// Account represents a blockchain account
type Account struct {
	Address Address `json:"address"`
	Balance uint64  `json:"balance"`
	Nonce   uint64  `json:"nonce"`
	PubKey  []byte  `json:"pub_key,omitempty"` // ed25519 public key
}

// NewAccount creates a new account with the given address
func NewAccount(addr Address) *Account {
	return &Account{
		Address: addr,
		Balance: 0,
		Nonce:   0,
	}
}

// Validate performs basic validation on the account
func (a *Account) Validate() error {
	if a.Balance < 0 {
		return fmt.Errorf("negative balance: %d", a.Balance)
	}
	return nil
}

// IncrementNonce increments the account nonce by 1
func (a *Account) IncrementNonce() {
	a.Nonce++
}

// MarshalBinary implements binary marshaling for storage
func (a *Account) MarshalBinary() ([]byte, error) {
	return json.Marshal(a)
}

// UnmarshalBinary implements binary unmarshaling for storage
func (a *Account) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, a)
}

// GenerateTestAddress generates a test address for development
func GenerateTestAddress() Address {
	pubKey := make([]byte, 20) // Simplified for testing
	return Address(pubKey)
}

// VerifySignature verifies an ed25519 signature for the given message
func VerifySignature(pubKey, message, signature []byte) bool {
	if len(pubKey) != ed25519.PublicKeySize {
		return false
	}
	return ed25519.Verify(pubKey, message, signature)
}
