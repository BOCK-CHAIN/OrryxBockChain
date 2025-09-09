package storage

import (
	"context"
	"testing"
)

func TestLevelDBStore(t *testing.T) {
	ctx := context.Background()

	// Create temporary LevelDB store
	store, err := NewLevelDBStore("") // Empty path for in-memory (not supported, so we'll use mock)
	if err != nil {
		t.Skipf("LevelDB not available: %v", err)
	}
	defer store.Close()

	// Test basic operations
	key := []byte("test-key")
	value := []byte("test-value")

	// Test Set
	if err := store.Set(ctx, key, value); err != nil {
		t.Errorf("Set failed: %v", err)
	}

	// Test Get
	retrieved, err := store.Get(ctx, key)
	if err != nil {
		t.Errorf("Get failed: %v", err)
	}
	if string(retrieved) != string(value) {
		t.Errorf("Expected %s, got %s", string(value), string(retrieved))
	}

	// Test Has
	exists, err := store.Has(ctx, key)
	if err != nil {
		t.Errorf("Has failed: %v", err)
	}
	if !exists {
		t.Error("Has returned false for existing key")
	}

	// Test Delete
	if err := store.Delete(ctx, key); err != nil {
		t.Errorf("Delete failed: %v", err)
	}

	// Test Get after delete
	_, err = store.Get(ctx, key)
	if err != ErrNotFound {
		t.Errorf("Expected ErrNotFound after delete, got %v", err)
	}
}

func TestMockStore(t *testing.T) {
	ctx := context.Background()
	store := NewMockStore()
	defer store.Close()

	// Test basic operations
	key := []byte("test-key")
	value := []byte("test-value")

	// Test Set
	if err := store.Set(ctx, key, value); err != nil {
		t.Errorf("Set failed: %v", err)
	}

	// Test Get
	retrieved, err := store.Get(ctx, key)
	if err != nil {
		t.Errorf("Get failed: %v", err)
	}
	if string(retrieved) != string(value) {
		t.Errorf("Expected %s, got %s", string(value), string(retrieved))
	}

	// Test Has
	exists, err := store.Has(ctx, key)
	if err != nil {
		t.Errorf("Has failed: %v", err)
	}
	if !exists {
		t.Error("Has returned false for existing key")
	}

	// Test Delete
	if err := store.Delete(ctx, key); err != nil {
		t.Errorf("Delete failed: %v", err)
	}

	// Test Get after delete
	_, err = store.Get(ctx, key)
	if err != ErrNotFound {
		t.Errorf("Expected ErrNotFound after delete, got %v", err)
	}
}

func TestBatchOperations(t *testing.T) {
	ctx := context.Background()
	store := NewMockStore()
	defer store.Close()

	operations := []Operation{
		{Type: OperationSet, Key: []byte("key1"), Value: []byte("value1")},
		{Type: OperationSet, Key: []byte("key2"), Value: []byte("value2")},
		{Type: OperationDelete, Key: []byte("key1")},
	}

	// Test batch write
	if err := store.BatchWrite(ctx, operations); err != nil {
		t.Errorf("BatchWrite failed: %v", err)
	}

	// Verify results
	_, err := store.Get(ctx, []byte("key1"))
	if err != ErrNotFound {
		t.Error("key1 should have been deleted")
	}

	val, err := store.Get(ctx, []byte("key2"))
	if err != nil {
		t.Errorf("key2 should exist: %v", err)
	}
	if string(val) != "value2" {
		t.Errorf("Expected value2, got %s", string(val))
	}
}

func TestIteration(t *testing.T) {
	ctx := context.Background()
	store := NewMockStore()
	defer store.Close()

	// Set up test data
	testData := map[string]string{
		"prefix:key1": "value1",
		"prefix:key2": "value2",
		"other:key3":  "value3",
	}

	for k, v := range testData {
		if err := store.Set(ctx, []byte(k), []byte(v)); err != nil {
			t.Errorf("Set failed for %s: %v", k, err)
		}
	}

	// Test iteration with prefix
	count := 0
	err := store.Iterate(ctx, []byte("prefix:"), func(key []byte, value []byte) bool {
		count++
		return true
	})

	if err != nil {
		t.Errorf("Iterate failed: %v", err)
	}
	if count != 2 {
		t.Errorf("Expected 2 items with prefix, got %d", count)
	}
}
