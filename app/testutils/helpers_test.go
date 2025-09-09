package testutils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/iPlatinum/bock/app/types"
)

// GenerateTestAddress generates a random test address
func GenerateTestAddress() types.Address {
	bytes := make([]byte, 20)
	_, err := rand.Read(bytes)
	if err != nil {
		panic(fmt.Sprintf("failed to generate random bytes: %v", err))
	}
	return types.Address(bytes)
}

// GenerateTestAddressString generates a random test address as hex string
func GenerateTestAddressString() string {
	return GenerateTestAddress().String()
}

// CreateTestAccount creates a test account with specified balance
func CreateTestAccount(balance uint64) *types.Account {
	addr := GenerateTestAddress()
	account := types.NewAccount(addr)
	account.Balance = balance
	return account
}

// MustAddressFromString converts a hex string to Address, panics on error
func MustAddressFromString(s string) types.Address {
	addr, err := types.AddressFromString(s)
	if err != nil {
		panic(fmt.Sprintf("invalid address string: %s", s))
	}
	return addr
}

// MustDecodeHex decodes a hex string, panics on error
func MustDecodeHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(fmt.Sprintf("invalid hex string: %s", s))
	}
	return b
}
