package crypto

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"

	"github.com/iPlatinuum/Orryx/internal/types"
	"golang.org/x/crypto/ed25519"
	"golang.org/x/crypto/sha3"
)

type KeyType uint8

const (
	KeyTypeEd25519   KeyType = 1
	KeyTypeSecp256k1 KeyType = 2
)

// Account represents a wallet keypair
type Account struct {
	Type    KeyType
	PubKey  []byte
	PrivKey []byte
	Address types.Address
}

// Ed25519

// GenEd25519 generates a new Ed25519 keypair and returns an Account.
func GenEd25519() (*Account, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	addr := AddressFromEd25519(pub)
	return &Account{
		Type:    KeyTypeEd25519,
		PrivKey: priv,
		PubKey:  pub,
		Address: addr,
	}, nil
}

// SignEd25519 signs a message with Ed25519 priv key.
func SignEd25519(priv ed25519.PrivateKey, msg []byte) ([]byte, error) {
	return ed25519.Sign(priv, msg), nil
}

// VerifyEd25519 verifies an Ed25519 signature.
func VerifyEd25519(pub ed25519.PublicKey, msg, sig []byte) bool {
	return ed25519.Verify(pub, msg, sig)
}

// AddressFromEd25519 derives a 20-byte address from Ed25519 pubkey using SHA3-256 and truncation
func AddressFromEd25519(pub ed25519.PublicKey) types.Address {
	hash := sha3.Sum256(pub)
	var addr types.Address
	copy(addr[:], hash[:20])
	return addr
}

// Secp256k1
// GenSecp256k1 generates a new Secp256k1 keypair and returns an Account
func GenSecp256k1() (*Account, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	pub := append(priv.PublicKey.X.Bytes(), priv.PublicKey.Y.Bytes()...)
	addr := AddressFromSecp256k1(&priv.PublicKey)
	privBytes := priv.D.Bytes()
	return &Account{
		Type:    KeyTypeSecp256k1,
		PrivKey: privBytes,
		PubKey:  pub,
		Address: addr,
	}, nil
}

// SignSecp256k1 signs a message hash using ECDSA/secp256k1
func SignSecp256k1(priv *ecdsa.PrivateKey, msg []byte) ([]byte, error) {
	hash := sha256.Sum256(msg)
	r, s, err := ecdsa.Sign(rand.Reader, priv, hash[:])
	if err != nil {
		return nil, err
	}
	rb, sb := r.Bytes(), s.Bytes()

	rbPadded := append(bytes.Repeat([]byte{0}, 32-len(rb)), rb...)
	sbPadded := append(bytes.Repeat([]byte{0}, 32-len(sb)), sb...)
	return append(rbPadded, sbPadded...), nil
}

// VerifySecp256k1 verifies an ECDSA/secp256k1 signature
func VerifySecp256k1(pub *ecdsa.PublicKey, msg, sig []byte) bool {
	if len(sig) != 64 {
		return false
	}
	r := new(big.Int).SetBytes(sig[:32])
	s := new(big.Int).SetBytes(sig[32:])
	hash := sha256.Sum256(msg)
	return ecdsa.Verify(pub, hash[:], r, s)
}

// AddressFromSecp256k1 derives a 20-byte address from secp256k1 pubkey (sha3 and truncation)
func AddressFromSecp256k1(pub *ecdsa.PublicKey) types.Address {
	xBytes := pub.X.Bytes()
	yBytes := pub.Y.Bytes()
	xy := append(xBytes, yBytes...)
	hash := sha3.Sum256(xy)
	var addr types.Address
	copy(addr[:], hash[:20])
	return addr
}

// Shared
func ParseHexKey(hexStr string) ([]byte, error) {
	return hex.DecodeString(hexStr)
}

// SignTx signs a transaction with the account
func (acct *Account) SignTx(tx *types.Tx) ([]byte, error) {
	msg := types.SerializeTx(tx)
	switch acct.Type {
	case KeyTypeEd25519:
		return SignEd25519(acct.PrivKey, msg)
	case KeyTypeSecp256k1:
		privKey := new(ecdsa.PrivateKey)
		privKey.D = new(big.Int).SetBytes(acct.PrivKey)
		privKey.PublicKey.Curve = elliptic.P256()
		return SignSecp256k1(privKey, msg)
	default:
		return nil, errors.New("unsupported key type")
	}
}

// VerifyTx verifies signature on a transaction

func VerifyTx(tx *types.Tx, pubKey []byte, keyType KeyType) bool {
	msg := types.SerializeTx(tx)
	switch keyType {
	case KeyTypeEd25519:
		return VerifyEd25519(ed25519.PublicKey(pubKey), msg, tx.Signature)
	case KeyTypeSecp256k1:
		if len(pubKey) != 64 {
			return false
		}
		x := new(big.Int).SetBytes(pubKey[:32])
		y := new(big.Int).SetBytes(pubKey[32:])
		pub := ecdsa.PublicKey{
			Curve: elliptic.P256(),
			X:     x,
			Y:     y,
		}
		return VerifySecp256k1(&pub, msg, tx.Signature)
	default:
		return false
	}
}
