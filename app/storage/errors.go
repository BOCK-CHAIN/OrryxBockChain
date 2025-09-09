package storage

import (
	"errors"
	"fmt"
)

// Common storage errors
var (
	ErrNotFound       = errors.New("not found")
	ErrInvalidKey     = errors.New("invalid key")
	ErrInvalidValue   = errors.New("invalid value")
	ErrDatabaseClosed = errors.New("database closed")
	ErrTxConflict     = errors.New("transaction conflict")
)

// Error represents a storage error with context
type Error struct {
	Op  string
	Key []byte
	Err error
}

func (e *Error) Error() string {
	return fmt.Sprintf("storage error (%s) on key %x: %v", e.Op, e.Key, e.Err)
}

func (e *Error) Unwrap() error {
	return e.Err
}
