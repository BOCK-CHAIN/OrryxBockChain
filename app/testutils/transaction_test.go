package testutils

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/iPlatinum/bock/app/types"
)

// CreateTestTransfer creates a test transfer transaction
func CreateTestTransfer(from, to types.Address, amount, fee uint64, nonce uint64) *types.Transaction {
	tx := types.NewTransaction(types.TxTypeTransfer, from)
	tx.To = to
	tx.Amount = amount
	tx.Fee = fee
	tx.Nonce = nonce
	tx.Timestamp = time.Now().Unix()
	// Note: Signature would be added after signing in real usage
	return tx
}

// TransactionToBytes converts transaction to JSON bytes for testing
func TransactionToBytes(tx *types.Transaction) ([]byte, error) {
	return json.Marshal(tx)
}

// BytesToTransaction converts JSON bytes back to transaction
func BytesToTransaction(data []byte) (*types.Transaction, error) {
	var tx types.Transaction
	if err := json.Unmarshal(data, &tx); err != nil {
		return nil, fmt.Errorf("failed to unmarshal transaction: %w", err)
	}
	return &tx, nil
}
