package types

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
)

// Hash represents a 32-byte cryptographic hash
type Hash [32]byte

func (h Hash) String() string {
	return hex.EncodeToString(h[:])
}

func HashFromBytes(data []byte) (Hash, error) {
	if len(data) != 32 {
		return Hash{}, errors.New("hash length is wrong")
	}
	var h Hash
	copy(h[:], data)
	return h, nil
}

// ComputeHash returns the SHA-256 hash of data.
func ComputeHash(data []byte) Hash {
	return sha256.Sum256(data)
}

// Address represents a 20-byte account or validator address.

type Address [20]byte

func (a Address) String() string {
	return hex.EncodeToString(a[:])
}

func AddressFromBytes(data []byte) (Address, error) {
	var a Address
	if len(data) != 20 {
		return a, errors.New("address length is wrong")
	}
	copy(a[:], data)
	return a, nil
}

// TxType identifies transaction type for future extension

type TxType uint8

const (
	TxTypeTransfer TxType = 0x01
	TxTypeStake    TxType = 0x02
)

// Tx represents a basic transaction
type Tx struct {
	Type      TxType  // Type of transaction
	From      Address // From whom?
	To        Address // To who? (Empty for stake tx)
	Amount    uint64  // Amount in smallest unit
	Fee       uint64  // Transaction fee
	Nonce     uint64  // Sequence number for replay protection
	Signature []byte  // Signature bytes (variable length)
}

// SerializeTx serializes Tx into byte form for hashing/signing

func SerializeTx(tx *Tx) []byte {
	var buf bytes.Buffer

	// Type (1 byte)
	buf.WriteByte(byte(tx.Type))

	// From (20 bytes)
	buf.Write(tx.From[:]) // use slice of array

	// To (20 bytes)
	buf.Write(tx.To[:]) // use slice of array

	// Amount (8 bytes big-endian)
	_ = binary.Write(&buf, binary.BigEndian, tx.Amount)

	// Fee (8 bytes)
	_ = binary.Write(&buf, binary.BigEndian, tx.Fee)

	// Nonce (8 bytes)
	_ = binary.Write(&buf, binary.BigEndian, tx.Nonce)

	// Signature length (2 bytes big-endian) and signature bytes
	sigLen := uint16(len(tx.Signature)) // use uint16 to match 2 bytes length
	_ = binary.Write(&buf, binary.BigEndian, sigLen)
	buf.Write(tx.Signature)

	return buf.Bytes()
}

// Hash returns the canonical hash of the Tx
func (tx *Tx) Hash() Hash {
	data := SerializeTx(tx)
	return ComputeHash(data)
}

// BlockHeader
type BlockHeader struct {
	Version   uint64
	PrevHash  Hash
	StateRoot Hash
	TxsRoot   Hash
	Proposer  Address
	Height    uint64
	TimeStamp uint64
	PoHTick   uint64
	Signature Signature
}

// SerializeBlockHeader serializes BlockHeader to byte slice
func SerializeBlockHeader(h *BlockHeader) []byte {
	var buf bytes.Buffer

	_ = binary.Write(&buf, binary.BigEndian, h.Version)
	buf.Write(h.PrevHash[:])
	buf.Write(h.StateRoot[:])
	buf.Write(h.TxsRoot[:])
	buf.Write(h.Proposer[:]) // Added missing proposer field serialization
	_ = binary.Write(&buf, binary.BigEndian, h.Height)
	_ = binary.Write(&buf, binary.BigEndian, h.TimeStamp)
	_ = binary.Write(&buf, binary.BigEndian, h.PoHTick)

	// Signature length and Signature bytes
	sigLen := uint16(len(h.Signature)) // use uint16 for signature length
	_ = binary.Write(&buf, binary.BigEndian, sigLen)
	buf.Write(h.Signature)

	return buf.Bytes()
}

// Hash returns the hash of the BlockHeader
func (h *BlockHeader) Hash() Hash {
	data := SerializeBlockHeader(h)
	return ComputeHash(data)
}

// Block represents a full block
type Block struct {
	Header BlockHeader
	Txs    []*Tx
}

// SerializeBlock serializes the full block (header + transactions)
func SerializeBlock(b *Block) []byte {
	var buf bytes.Buffer

	buf.Write(SerializeBlockHeader(&b.Header))

	for _, tx := range b.Txs {
		txBytes := SerializeTx(tx) // tx is already pointer; no need &tx
		_ = binary.Write(&buf, binary.BigEndian, uint32(len(txBytes)))
		buf.Write(txBytes)
	}

	return buf.Bytes()
}

// Hash returns the block hash (header hash)
func (b *Block) Hash() Hash {
	return b.Header.Hash()
}

type Signature []byte

func (a *Address) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if len(s) >= 2 && s[:2] == "0x" {
		s = s[2:]
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return fmt.Errorf("failed decoding Address hex: %w", err)
	}
	if len(b) != len(a) {
		return fmt.Errorf("invalid Address length: expected %d, got %d", len(a), len(b))
	}
	copy(a[:], b)
	return nil
}

func (a Address) MarshalJSON() ([]byte, error) {
	s := fmt.Sprintf("\"0x%x\"", a[:])
	return []byte(s), nil
}

func (tx *Tx) Validate() error {
	if tx.From.Empty() {
		return errors.New("tx From address is empty")
	}
	if tx.To.Empty() {
		return errors.New("tx To address is empty")
	}
	if tx.Amount == 0 {
		return errors.New("tx amount must be > 0")
	}
	return nil
}

func (a Address) Empty() bool {
	for _, b := range a[:] {
		if b != 0 {
			return false
		}
	}
	return true
}

func (a Address) Bytes() []byte {
	return a[:]
}
