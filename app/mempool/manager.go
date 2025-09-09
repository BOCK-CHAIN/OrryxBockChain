package mempool

import (
	"context"
	"sync"
	"time"

	"github.com/iPlatinum/bock/app/types"
	"go.uber.org/zap"
)

// MempoolManager manages the transaction mempool
type MempoolManager struct {
	mu            sync.RWMutex
	transactions  map[string]*types.Transaction // txHash -> transaction
	accountNonces map[types.Address]uint64      // account -> highest nonce
	logger        *zap.Logger
	maxSize       int
}

// NewMempoolManager creates a new mempool manager
func NewMempoolManager(logger *zap.Logger, maxSize int) *MempoolManager {
	return &MempoolManager{
		transactions:  make(map[string]*types.Transaction),
		accountNonces: make(map[types.Address]uint64),
		logger:        logger,
		maxSize:       maxSize,
	}
}

// CheckTx validates a transaction and adds it to the mempool
func (m *MempoolManager) CheckTx(ctx context.Context, tx *types.Transaction) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Basic validation
	if err := tx.Validate(); err != nil {
		return err
	}

	// Check mempool size
	if len(m.transactions) >= m.maxSize {
		return types.ErrInvalidTx
	}

	// Check if transaction already exists
	txHash := m.getTxHash(tx)
	if _, exists := m.transactions[txHash]; exists {
		return types.ErrDuplicateTx
	}

	// Check nonce against mempool and current state
	currentNonce, exists := m.accountNonces[tx.From]
	if exists && tx.Nonce <= currentNonce {
		return types.ErrInvalidNonce
	}

	// Add to mempool
	m.transactions[txHash] = tx
	if !exists || tx.Nonce > currentNonce {
		m.accountNonces[tx.From] = tx.Nonce
	}

	m.logger.Debug("Transaction added to mempool",
		zap.String("type", tx.Type),
		zap.String("from", tx.From.String()),
		zap.Uint64("nonce", tx.Nonce),
		zap.Uint64("fee", tx.Fee))

	return nil
}

// GetPendingTransactions returns all transactions in the mempool
func (m *MempoolManager) GetPendingTransactions() []*types.Transaction {
	m.mu.RLock()
	defer m.mu.RUnlock()

	txs := make([]*types.Transaction, 0, len(m.transactions))
	for _, tx := range m.transactions {
		txs = append(txs, tx)
	}
	return txs
}

// RemoveTransactions removes transactions from the mempool
func (m *MempoolManager) RemoveTransactions(txHashes []string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, txHash := range txHashes {
		delete(m.transactions, txHash)
	}
}

// GetTransaction returns a transaction by hash
func (m *MempoolManager) GetTransaction(txHash string) (*types.Transaction, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tx, exists := m.transactions[txHash]
	return tx, exists
}

// Size returns the current size of the mempool
func (m *MempoolManager) Size() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.transactions)
}

// Clear removes all transactions from the mempool
func (m *MempoolManager) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.transactions = make(map[string]*types.Transaction)
	m.accountNonces = make(map[types.Address]uint64)
}

// Prune removes expired transactions from the mempool
func (m *MempoolManager) Prune() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	pruned := 0
	now := time.Now().Unix()
	for txHash, tx := range m.transactions {
		// Remove transactions older than 1 hour
		if now-tx.Timestamp > 3600 {
			delete(m.transactions, txHash)
			pruned++
		}
	}
	return pruned
}

// getTxHash generates a hash for the transaction
func (m *MempoolManager) getTxHash(tx *types.Transaction) string {
	// Simple hash for now - in production use proper cryptographic hash
	signBytes, _ := tx.GetSignBytes()
	return string(signBytes) // This is simplified; use proper hashing in production
}
