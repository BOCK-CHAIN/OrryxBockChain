package storage

import (
	"context"
	"sync"
)

// Store interface defines the storage operations
type Store interface {
	// Basic operations
	Get(ctx context.Context, key []byte) ([]byte, error)
	Set(ctx context.Context, key []byte, value []byte) error
	Delete(ctx context.Context, key []byte) error
	Has(ctx context.Context, key []byte) (bool, error)

	// Batch operations
	BatchWrite(ctx context.Context, operations []Operation) error

	// Iteration
	Iterate(ctx context.Context, prefix []byte, fn func(key []byte, value []byte) bool) error

	// Transactions
	BeginTx(ctx context.Context) (Transaction, error)

	// Maintenance
	Close() error
	Compact() error
}

// Transaction represents a database transaction
type Transaction interface {
	Get(key []byte) ([]byte, error)
	Set(key []byte, value []byte) error
	Delete(key []byte) error
	Commit() error
	Rollback() error
}

// OperationType defines batch operation types
type OperationType int

const (
	OperationSet OperationType = iota
	OperationDelete
)

// Operation represents a batch write operation
type Operation struct {
	Type  OperationType
	Key   []byte
	Value []byte
}

// MockStore is a thread-safe in-memory store for testing
type MockStore struct {
	mu    sync.RWMutex
	store map[string][]byte
}

// NewMockStore creates a new in-memory mock store
func NewMockStore() *MockStore {
	return &MockStore{
		store: make(map[string][]byte),
	}
}

func (m *MockStore) Get(ctx context.Context, key []byte) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	val, exists := m.store[string(key)]
	if !exists {
		return nil, ErrNotFound
	}
	return val, nil
}

func (m *MockStore) Set(ctx context.Context, key []byte, value []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.store[string(key)] = value
	return nil
}

func (m *MockStore) Delete(ctx context.Context, key []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.store, string(key))
	return nil
}

func (m *MockStore) Has(ctx context.Context, key []byte) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	_, exists := m.store[string(key)]
	return exists, nil
}

func (m *MockStore) BatchWrite(ctx context.Context, operations []Operation) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, op := range operations {
		switch op.Type {
		case OperationSet:
			m.store[string(op.Key)] = op.Value
		case OperationDelete:
			delete(m.store, string(op.Key))
		}
	}
	return nil
}

func (m *MockStore) Iterate(ctx context.Context, prefix []byte, fn func(key []byte, value []byte) bool) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	prefixStr := string(prefix)
	for k, v := range m.store {
		if len(prefix) == 0 || (len(k) >= len(prefixStr) && k[:len(prefixStr)] == prefixStr) {
			if !fn([]byte(k), v) {
				break
			}
		}
	}
	return nil
}

func (m *MockStore) BeginTx(ctx context.Context) (Transaction, error) {
	return &MockTransaction{store: m}, nil
}

func (m *MockStore) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.store = nil
	return nil
}

func (m *MockStore) Compact() error {
	return nil
}

// MockTransaction implements Transaction for MockStore
type MockTransaction struct {
	store      *MockStore
	operations []Operation
}

func (t *MockTransaction) Get(key []byte) ([]byte, error) {
	return t.store.Get(context.Background(), key)
}

func (t *MockTransaction) Set(key []byte, value []byte) error {
	t.operations = append(t.operations, Operation{Type: OperationSet, Key: key, Value: value})
	return nil
}

func (t *MockTransaction) Delete(key []byte) error {
	t.operations = append(t.operations, Operation{Type: OperationDelete, Key: key})
	return nil
}

func (t *MockTransaction) Commit() error {
	return t.store.BatchWrite(context.Background(), t.operations)
}

func (t *MockTransaction) Rollback() error {
	t.operations = nil
	return nil
}
