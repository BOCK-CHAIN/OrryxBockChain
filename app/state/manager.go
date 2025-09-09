package state

import (
	"context"
	"fmt"
	"sync"
)

// GenesisDoc placeholder (adjust if you have a real one in types package)
type GenesisDoc struct {
	ChainID string
}

// -----------------------------------------------------------------------------
// Store + Transaction interfaces (mocked for now)

type Operation struct {
	Type  string
	Key   []byte
	Value []byte
}

const (
	OpSet    = "set"
	OpDelete = "delete"
)

type Store interface {
	Get(ctx context.Context, key []byte) ([]byte, error)
	Set(ctx context.Context, key []byte, value []byte) error
	Delete(ctx context.Context, key []byte) error
	BeginTx(ctx context.Context) (Transaction, error)
	BatchWrite(ctx context.Context, ops []Operation) error
	Compact() error
}

type Transaction interface {
	Get(ctx context.Context, key []byte) ([]byte, error)
	Set(ctx context.Context, key []byte, value []byte) error
	Delete(ctx context.Context, key []byte) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

// -----------------------------------------------------------------------------
// StateManager

type StateManager struct {
	chainID string
	store   Store
}

func NewStateManager(chainID string, store Store) *StateManager {
	return &StateManager{
		chainID: chainID,
		store:   store,
	}
}

func (sm *StateManager) InitGenesis(ctx context.Context, genesis GenesisDoc) error {
	return sm.store.Set(ctx, []byte("chain_id"), []byte(sm.chainID))
}

// -----------------------------------------------------------------------------
// In-memory store + tx

type memStore struct {
	data map[string][]byte
	mu   sync.RWMutex
}

func NewMemStore() *memStore {
	return &memStore{
		data: make(map[string][]byte),
	}
}

func (m *memStore) Get(ctx context.Context, key []byte) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.data[string(key)], nil
}

func (m *memStore) Set(ctx context.Context, key []byte, value []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[string(key)] = value
	return nil
}

func (m *memStore) Delete(ctx context.Context, key []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, string(key))
	return nil
}

func (m *memStore) BeginTx(ctx context.Context) (Transaction, error) {
	return &memTx{store: m}, nil
}

func (m *memStore) BatchWrite(ctx context.Context, ops []Operation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, op := range ops {
		switch op.Type {
		case OpSet:
			m.data[string(op.Key)] = op.Value
		case OpDelete:
			delete(m.data, string(op.Key))
		default:
			return fmt.Errorf("unsupported op %v", op.Type)
		}
	}
	return nil
}

func (m *memStore) Compact() error {
	return nil // no-op for memstore
}

type memTx struct {
	store *memStore
}

func (tx *memTx) Get(ctx context.Context, key []byte) ([]byte, error) {
	return tx.store.Get(ctx, key)
}

func (tx *memTx) Set(ctx context.Context, key []byte, value []byte) error {
	return tx.store.Set(ctx, key, value)
}

func (tx *memTx) Delete(ctx context.Context, key []byte) error {
	return tx.store.Delete(ctx, key)
}

func (tx *memTx) Commit(ctx context.Context) error {
	return nil
}

func (tx *memTx) Rollback(ctx context.Context) error {
	return nil
}
