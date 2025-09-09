package storage

import (
	"context"
	"fmt"
	"sync"

	"github.com/syndtr/goleveldb/leveldb"
	"github.com/syndtr/goleveldb/leveldb/errors"
	"github.com/syndtr/goleveldb/leveldb/opt"
	"github.com/syndtr/goleveldb/leveldb/util"
)

// LevelDBStore implements Store using LevelDB
type LevelDBStore struct {
	db   *leveldb.DB
	path string
	mu   sync.RWMutex
}

// NewLevelDBStore creates a new LevelDB store
func NewLevelDBStore(path string) (*LevelDBStore, error) {
	opts := &opt.Options{
		CompactionTableSize: 2 * 1024 * 1024, // 2MB
		WriteBuffer:         4 * 1024 * 1024, // 4MB
	}

	db, err := leveldb.OpenFile(path, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to open LevelDB: %w", err)
	}

	return &LevelDBStore{
		db:   db,
		path: path,
	}, nil
}

func (l *LevelDBStore) Get(ctx context.Context, key []byte) ([]byte, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if l.db == nil {
		return nil, ErrDatabaseClosed
	}

	value, err := l.db.Get(key, nil)
	if err != nil {
		if err == errors.ErrNotFound {
			return nil, ErrNotFound
		}
		return nil, &Error{Op: "get", Key: key, Err: err}
	}
	return value, nil
}

func (l *LevelDBStore) Set(ctx context.Context, key []byte, value []byte) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.db == nil {
		return ErrDatabaseClosed
	}

	if err := l.db.Put(key, value, nil); err != nil {
		return &Error{Op: "set", Key: key, Err: err}
	}
	return nil
}

func (l *LevelDBStore) Delete(ctx context.Context, key []byte) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.db == nil {
		return ErrDatabaseClosed
	}

	if err := l.db.Delete(key, nil); err != nil {
		return &Error{Op: "delete", Key: key, Err: err}
	}
	return nil
}

func (l *LevelDBStore) Has(ctx context.Context, key []byte) (bool, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if l.db == nil {
		return false, ErrDatabaseClosed
	}

	return l.db.Has(key, nil)
}

func (l *LevelDBStore) BatchWrite(ctx context.Context, operations []Operation) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.db == nil {
		return ErrDatabaseClosed
	}

	batch := new(leveldb.Batch)
	for _, op := range operations {
		switch op.Type {
		case OperationSet:
			batch.Put(op.Key, op.Value)
		case OperationDelete:
			batch.Delete(op.Key)
		}
	}

	if err := l.db.Write(batch, nil); err != nil {
		return &Error{Op: "batch_write", Key: nil, Err: err}
	}
	return nil
}

func (l *LevelDBStore) Iterate(ctx context.Context, prefix []byte, fn func(key []byte, value []byte) bool) error {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if l.db == nil {
		return ErrDatabaseClosed
	}

	iter := l.db.NewIterator(util.BytesPrefix(prefix), nil)
	defer iter.Release()

	for iter.Next() {
		if !fn(iter.Key(), iter.Value()) {
			break
		}
	}
	return iter.Error()
}

func (l *LevelDBStore) BeginTx(ctx context.Context) (Transaction, error) {
	return &LevelDBTransaction{store: l}, nil
}

func (l *LevelDBStore) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.db != nil {
		err := l.db.Close()
		l.db = nil
		return err
	}
	return nil
}

func (l *LevelDBStore) Compact() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.db == nil {
		return ErrDatabaseClosed
	}

	return l.db.CompactRange(util.Range{})
}

// LevelDBTransaction implements Transaction for LevelDBStore
type LevelDBTransaction struct {
	store    *LevelDBStore
	batch    *leveldb.Batch
	snapshot *leveldb.Snapshot
}

func (t *LevelDBTransaction) Get(key []byte) ([]byte, error) {
	if t.snapshot != nil {
		return t.snapshot.Get(key, nil)
	}
	return t.store.Get(context.Background(), key)
}

func (t *LevelDBTransaction) Set(key []byte, value []byte) error {
	if t.batch == nil {
		t.batch = new(leveldb.Batch)
	}
	t.batch.Put(key, value)
	return nil
}

func (t *LevelDBTransaction) Delete(key []byte) error {
	if t.batch == nil {
		t.batch = new(leveldb.Batch)
	}
	t.batch.Delete(key)
	return nil
}

func (t *LevelDBTransaction) Commit() error {
	defer func() {
		if t.snapshot != nil {
			t.snapshot.Release()
		}
	}()

	if t.batch != nil && t.batch.Len() > 0 {
		return t.store.db.Write(t.batch, nil)
	}
	return nil
}

func (t *LevelDBTransaction) Rollback() error {
	if t.snapshot != nil {
		t.snapshot.Release()
	}
	t.batch = nil
	return nil
}
