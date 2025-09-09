package types

import (
	"testing"
)

func TestAddress(t *testing.T) {
	// Test Address creation and conversion
	addr := GenerateTestAddress()

	// Test String conversion
	str := addr.String()
	if len(str) != 40 {
		t.Errorf("Expected address string length 40, got %d", len(str))
	}

	// Test Bytes conversion
	bytes := addr.Bytes()
	if len(bytes) != 20 {
		t.Errorf("Expected address bytes length 20, got %d", len(bytes))
	}

	// Test AddressFromBytes
	addr2, err := AddressFromBytes(bytes)
	if err != nil {
		t.Errorf("AddressFromBytes failed: %v", err)
	}
	if addr != addr2 {
		t.Error("AddressFromBytes did not recreate original address")
	}

	// Test AddressFromString
	addr3, err := AddressFromString(str)
	if err != nil {
		t.Errorf("AddressFromString failed: %v", err)
	}
	if addr != addr3 {
		t.Error("AddressFromString did not recreate original address")
	}

	// Test invalid address
	_, err = AddressFromBytes([]byte{1, 2, 3}) // Too short
	if err == nil {
		t.Error("Expected error for short address bytes")
	}

	_, err = AddressFromString("nothex") // Invalid hex
	if err == nil {
		t.Error("Expected error for invalid hex string")
	}
}

func TestAccount(t *testing.T) {
	addr := GenerateTestAddress()
	account := NewAccount(addr)

	// Test initial values
	if account.Balance != 0 {
		t.Errorf("Expected initial balance 0, got %d", account.Balance)
	}
	if account.Nonce != 0 {
		t.Errorf("Expected initial nonce 0, got %d", account.Nonce)
	}
	if account.Address != addr {
		t.Error("Account address mismatch")
	}

	// Test nonce increment
	account.IncrementNonce()
	if account.Nonce != 1 {
		t.Errorf("Expected nonce 1 after increment, got %d", account.Nonce)
	}

	// Test validation
	if err := account.Validate(); err != nil {
		t.Errorf("Valid account failed validation: %v", err)
	}

	// Test marshaling
	bytes, err := account.MarshalBinary()
	if err != nil {
		t.Errorf("MarshalBinary failed: %v", err)
	}

	var account2 Account
	if err := account2.UnmarshalBinary(bytes); err != nil {
		t.Errorf("UnmarshalBinary failed: %v", err)
	}

	if account.Address != account2.Address {
		t.Error("Address mismatch after marshal/unmarshal")
	}
	if account.Balance != account2.Balance {
		t.Error("Balance mismatch after marshal/unmarshal")
	}
	if account.Nonce != account2.Nonce {
		t.Error("Nonce mismatch after marshal/unmarshal")
	}
}

func TestAccountKeyFunctions(t *testing.T) {
	addr := GenerateTestAddress()
	key := AccountKey(addr)

	// Test IsAccountKey
	if !IsAccountKey(key) {
		t.Error("IsAccountKey returned false for account key")
	}

	// Test AddressFromAccountKey
	addr2, err := AddressFromAccountKey(key)
	if err != nil {
		t.Errorf("AddressFromAccountKey failed: %v", err)
	}
	if addr != addr2 {
		t.Error("AddressFromAccountKey returned different address")
	}

	// Test invalid account key
	_, err = AddressFromAccountKey([]byte("invalid"))
	if err == nil {
		t.Error("Expected error for invalid account key")
	}
}
