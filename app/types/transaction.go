package types

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/golang/protobuf/proto"
)

// Transaction types
const (
	TxTypeTransfer          = "transfer"
	TxTypeStakeBond         = "stake_bond"
	TxTypeStakeUnbond       = "stake_unbond"
	TxTypeRegisterValidator = "register_validator"
	TxTypeContractDeploy    = "contract_deploy"
	TxTypeContractCall      = "contract_call"
)

// Transaction represents a blockchain transaction
type Transaction struct {
	Type      string  `json:"type"`
	From      Address `json:"from"`
	To        Address `json:"to,omitempty"`
	Amount    uint64  `json:"amount,omitempty"`
	Nonce     uint64  `json:"nonce"`
	Fee       uint64  `json:"fee"`
	GasLimit  uint64  `json:"gas_limit,omitempty"`
	GasPrice  uint64  `json:"gas_price,omitempty"`
	Data      []byte  `json:"data,omitempty"`
	Timestamp int64   `json:"timestamp"`
	Signature []byte  `json:"signature,omitempty"`
}

// NewTransaction creates a new transaction
func NewTransaction(txType string, from Address) *Transaction {
	return &Transaction{
		Type:      txType,
		From:      from,
		Nonce:     0,
		Fee:       0,
		Timestamp: time.Now().Unix(),
	}
}

// Validate performs basic transaction validation
func (tx *Transaction) Validate() error {
	if tx.Type == "" {
		return fmt.Errorf("%w: missing type", ErrInvalidTx)
	}
	if tx.From == (Address{}) {
		return fmt.Errorf("%w: missing from address", ErrInvalidTx)
	}
	if tx.Nonce < 0 {
		return fmt.Errorf("%w: invalid nonce", ErrInvalidNonce)
	}
	if tx.Amount < 0 {
		return fmt.Errorf("%w: invalid amount", ErrInvalidAmount)
	}
	if tx.Fee < 0 {
		return fmt.Errorf("%w: invalid fee", ErrInvalidAmount)
	}
	if tx.Timestamp <= 0 {
		return fmt.Errorf("%w: invalid timestamp", ErrInvalidTx)
	}

	// Check if transaction is expired (10 minutes)
	if time.Now().Unix()-tx.Timestamp > 600 {
		return ErrTxExpired
	}

	return nil
}

// GetSignBytes returns the bytes that should be signed for this transaction
func (tx *Transaction) GetSignBytes() ([]byte, error) {
	// Create a copy without the signature for signing
	signTx := *tx
	signTx.Signature = nil

	// Use JSON marshaling for simplicity (protobuf would be more efficient)
	return json.Marshal(signTx)
}

// VerifySignature verifies the transaction signature
func (tx *Transaction) VerifySignature(pubKey []byte) bool {
	if len(tx.Signature) == 0 {
		return false
	}

	signBytes, err := tx.GetSignBytes()
	if err != nil {
		return false
	}

	return VerifySignature(pubKey, signBytes, tx.Signature)
}

// TotalCost returns the total cost of the transaction (amount + fee)
func (tx *Transaction) TotalCost() uint64 {
	return tx.Amount + tx.Fee
}

// Size returns the approximate size of the transaction in bytes
func (tx *Transaction) Size() int {
	// Rough estimate: type(16) + addresses(40) + numbers(48) + data + signature
	size := 16 + 40 + 48 + len(tx.Data) + len(tx.Signature)
	if size < 100 {
		return 100 // Minimum transaction size
	}
	return size
}

// MarshalBinary implements binary marshaling for storage
func (tx *Transaction) MarshalBinary() ([]byte, error) {
	return proto.Marshal(tx.ToProto())
}

// UnmarshalBinary implements binary unmarshaling for storage
func (tx *Transaction) UnmarshalBinary(data []byte) error {
	pbTx := &TransactionProto{}
	if err := proto.Unmarshal(data, pbTx); err != nil {
		return err
	}
	return tx.FromProto(pbTx)
}

// ToProto converts to protobuf format
func (tx *Transaction) ToProto() *TransactionProto {
	return &TransactionProto{
		Type:      tx.Type,
		From:      tx.From[:],
		To:        tx.To[:],
		Amount:    tx.Amount,
		Nonce:     tx.Nonce,
		Fee:       tx.Fee,
		GasLimit:  tx.GasLimit,
		GasPrice:  tx.GasPrice,
		Data:      tx.Data,
		Timestamp: tx.Timestamp,
		Signature: tx.Signature,
	}
}

// FromProto converts from protobuf format
func (tx *Transaction) FromProto(pb *TransactionProto) error {
	tx.Type = pb.Type
	copy(tx.From[:], pb.From)
	copy(tx.To[:], pb.To)
	tx.Amount = pb.Amount
	tx.Nonce = pb.Nonce
	tx.Fee = pb.Fee
	tx.GasLimit = pb.GasLimit
	tx.GasPrice = pb.GasPrice
	tx.Data = pb.Data
	tx.Timestamp = pb.Timestamp
	tx.Signature = pb.Signature
	return nil
}

// TransactionProto is the protobuf representation of a transaction
// This would be in a separate .proto file, but we'll define it here for simplicity
type TransactionProto struct {
	Type      string `protobuf:"bytes,1,opt,name=type,proto3" json:"type,omitempty"`
	From      []byte `protobuf:"bytes,2,opt,name=from,proto3" json:"from,omitempty"`
	To        []byte `protobuf:"bytes,3,opt,name=to,proto3" json:"to,omitempty"`
	Amount    uint64 `protobuf:"varint,4,opt,name=amount,proto3" json:"amount,omitempty"`
	Nonce     uint64 `protobuf:"varint,5,opt,name=nonce,proto3" json:"nonce,omitempty"`
	Fee       uint64 `protobuf:"varint,6,opt,name=fee,proto3" json:"fee,omitempty"`
	GasLimit  uint64 `protobuf:"varint,7,opt,name=gas_limit,json=gasLimit,proto3" json:"gas_limit,omitempty"`
	GasPrice  uint64 `protobuf:"varint,8,opt,name=gas_price,json=gasPrice,proto3" json:"gas_price,omitempty"`
	Data      []byte `protobuf:"bytes,9,opt,name=data,proto3" json:"data,omitempty"`
	Timestamp int64  `protobuf:"varint,10,opt,name=timestamp,proto3" json:"timestamp,omitempty"`
	Signature []byte `protobuf:"bytes,11,opt,name=signature,proto3" json:"signature,omitempty"`
}

func (x *TransactionProto) Reset()         { *x = TransactionProto{} }
func (x *TransactionProto) String() string { return proto.CompactTextString(x) }
func (*TransactionProto) ProtoMessage()    {}
