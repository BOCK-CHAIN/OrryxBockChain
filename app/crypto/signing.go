package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"

	"golang.org/x/crypto/sha3"
)

// GenerateKeyPair generates a new ed25519 key pair
func GenerateKeyPair() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate key pair: %w", err)
	}
	return publicKey, privateKey, nil
}

// Sign signs a message with the private key
func Sign(privateKey ed25519.PrivateKey, message []byte) ([]byte, error) {
	if len(privateKey) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid private key size")
	}
	return ed25519.Sign(privateKey, message), nil
}

// Verify verifies a signature with the public key
func Verify(publicKey ed25519.PublicKey, message, signature []byte) bool {
	if len(publicKey) != ed25519.PublicKeySize {
		return false
	}
	return ed25519.Verify(publicKey, message, signature)
}

// AddressFromPublicKey derives an address from a public key
func AddressFromPublicKey(publicKey ed25519.PublicKey) ([20]byte, error) {
	if len(publicKey) != ed25519.PublicKeySize {
		return [20]byte{}, fmt.Errorf("invalid public key size")
	}

	// Use SHA3-256 hash of the public key, then take first 20 bytes
	hash := sha3.Sum256(publicKey)
	var address [20]byte
	copy(address[:], hash[:20])
	return address, nil
}

// PublicKeyFromPrivate derives public key from private key
func PublicKeyFromPrivate(privateKey ed25519.PrivateKey) (ed25519.PublicKey, error) {
	if len(privateKey) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid private key size")
	}
	return privateKey.Public().(ed25519.PublicKey), nil
}

// GenerateTestKeyPair generates a deterministic test key pair for development
func GenerateTestKeyPair(seed string) (ed25519.PublicKey, ed25519.PrivateKey) {
	// Use SHA3-256 of seed as deterministic private key
	hash := sha3.Sum256([]byte(seed))
	privateKey := ed25519.NewKeyFromSeed(hash[:])
	return privateKey.Public().(ed25519.PublicKey), privateKey
}
