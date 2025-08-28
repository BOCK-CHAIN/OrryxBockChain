package storage

import (
	"encoding/binary"
	"errors"
	"path/filepath"
	"sync"

	"github.com/iPlatinuum/Orryx/internal/types"
	"github.com/syndtr/goleveldb/leveldb"
)

type DB struct {
	ldb *leveldb.DB
	mtx sync.RWMutex
}

func Open(path string) (*DB, error) {

	db, err := leveldb.OpenFile(filepath.Clean(path), nil)
	if err != nil {
		return nil, err
	}
	return &DB{ldb: db}, nil
}

func (db *DB) Close() error {
	return db.ldb.Close()
}

// SaveBlock stores a full block and its metadata
func (db *DB) SaveBlock(height uint64, block *types.Block) error {
	db.mtx.Lock()
	defer db.mtx.Unlock()
	key := blockKey(height)
	data := types.SerializeBlock(block)
	if err := db.ldb.Put(key, data, nil); err != nil {
		return err
	}

	if err := db.setTipHeight(height); err != nil {
		return err
	}

	if err := db.setTipHash(block.Hash()); err != nil {
		return err
	}
	return nil
}

// GetBlock retrieves a block by height.
func (db *DB) GetBlock(height uint64) (*types.Block, error) {
	db.mtx.RLock()
	defer db.mtx.RUnlock()
	key := blockKey(height)
	data, err := db.ldb.Get(key, nil)
	if err != nil {
		return nil, err
	}
	return DeserializeBlock(data)
}

// SaveTx stores a transaction indexed by its hash
func (db *DB) SaveTx(tx *types.Tx) error {
	db.mtx.Lock()
	defer db.mtx.Unlock()
	key := txKey(tx.Hash())
	data := types.SerializeTx(tx)
	return db.ldb.Put(key, data, nil)
}

// GetTx retrieves a transaction by its hash
func (db *DB) GetTx(hash types.Hash) (*types.Tx, error) {
	db.mtx.RLock()
	defer db.mtx.RUnlock()
	key := txKey(hash)
	data, err := db.ldb.Get(key, nil)
	if err != nil {
		return nil, err
	}
	return DeserializeTx(data)
}

// TipHeight/Hash Metadata

const (
	tipHeightKey = "chain/tipHeight"
	tipHashKey   = "chain/tipHash"
)

// setTipHeight stores chain tip height.
func (db *DB) setTipHeight(height uint64) error {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], height)
	return db.ldb.Put([]byte(tipHeightKey), buf[:], nil)
}

// GetTipHeight gets tip height.
func (db *DB) GetTipHeight() (uint64, error) {
	buf, err := db.ldb.Get([]byte(tipHeightKey), nil)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(buf), nil
}

// setTipHash stores tip block hash.
func (db *DB) setTipHash(hash types.Hash) error {
	return db.ldb.Put([]byte(tipHashKey), hash[:], nil)
}

// GetTipHash gets tip block hash.
func (db *DB) GetTipHash() (types.Hash, error) {
	buf, err := db.ldb.Get([]byte(tipHashKey), nil)
	if err != nil {
		return types.Hash{}, err
	}
	return types.HashFromBytes(buf)
}

// Helper functions to make keys
func blockKey(height uint64) []byte {
	var buf [17]byte
	copy(buf[:9], []byte("block/ht/"))
	binary.BigEndian.PutUint64(buf[9:], height)
	return buf[:]
}

func txKey(hash types.Hash) []byte {
	return append([]byte("tx/"), hash[:]...)
}

func DeserializeTx(data []byte) (*types.Tx, error) {
	if len(data) < 1+20+20+8+8+8+2 { // minimum length including signature length
		return nil, errors.New("tx data too short")
	}

	tx := &types.Tx{}
	offset := 0

	// Type (1 byte)
	tx.Type = types.TxType(data[offset])
	offset++

	// From Address (20 bytes)
	copy(tx.From[:], data[offset:offset+20])
	offset += 20

	// To Address (20 bytes)
	copy(tx.To[:], data[offset:offset+20])
	offset += 20

	// Amount (8 bytes)
	tx.Amount = binary.BigEndian.Uint64(data[offset : offset+8])
	offset += 8

	// Fee (8 bytes)
	tx.Fee = binary.BigEndian.Uint64(data[offset : offset+8])
	offset += 8

	// Nonce (8 bytes)
	tx.Nonce = binary.BigEndian.Uint64(data[offset : offset+8])
	offset += 8

	// Signature length (2 bytes)
	sigLen := binary.BigEndian.Uint16(data[offset : offset+2])
	offset += 2

	if len(data) < offset+int(sigLen) {
		return nil, errors.New("tx signature truncated")
	}

	tx.Signature = make([]byte, sigLen)
	copy(tx.Signature, data[offset:offset+int(sigLen)])
	offset += int(sigLen)

	// Validate deserialized data
	if err := tx.Validate(); err != nil {
		return nil, err
	}

	return tx, nil
}

func DeserializeBlock(data []byte) (*types.Block, error) {
	if len(data) < 8+32*3+20+8*3+2+4 {
		return nil, errors.New("block data too short")
	}

	block := &types.Block{}
	offset := 0

	// Deserialize header fields
	block.Header.Version = binary.BigEndian.Uint64(data[offset:])
	offset += 8

	copy(block.Header.PrevHash[:], data[offset:offset+32])
	offset += 32

	copy(block.Header.StateRoot[:], data[offset:offset+32])
	offset += 32

	copy(block.Header.TxsRoot[:], data[offset:offset+32])
	offset += 32

	copy(block.Header.Proposer[:], data[offset:offset+20])
	offset += 20

	block.Header.Height = binary.BigEndian.Uint64(data[offset:])
	offset += 8

	block.Header.TimeStamp = binary.BigEndian.Uint64(data[offset:])
	offset += 8

	block.Header.PoHTick = binary.BigEndian.Uint64(data[offset:])
	offset += 8

	// Signature length (2 bytes)
	sigLen := binary.BigEndian.Uint16(data[offset : offset+2])
	offset += 2

	if len(data) < offset+int(sigLen) {
		return nil, errors.New("block signature truncated")
	}

	block.Header.Signature = make([]byte, sigLen)
	copy(block.Header.Signature, data[offset:offset+int(sigLen)])
	offset += int(sigLen)

	// Number of transactions (4 bytes)
	txCount := binary.BigEndian.Uint32(data[offset:])
	offset += 4

	block.Txs = make([]*types.Tx, 0, txCount)

	// Deserialize each transaction
	for i := uint32(0); i < txCount; i++ {
		if len(data) < offset+4 {
			return nil, errors.New("transaction length missing")
		}

		// Transaction length prefix
		txLen := binary.BigEndian.Uint32(data[offset:])
		offset += 4

		if len(data) < offset+int(txLen) {
			return nil, errors.New("transaction data truncated")
		}

		txData := data[offset : offset+int(txLen)]
		offset += int(txLen)

		tx, err := DeserializeTx(txData)
		if err != nil {
			return nil, err
		}

		block.Txs = append(block.Txs, tx)
	}

	// Validate block header
	if block.Header.Height == 0 {
		return nil, errors.New("block height cannot be zero")
	}

	// Validate transactions
	for _, tx := range block.Txs {
		if err := tx.Validate(); err != nil {
			return nil, err
		}
	}

	return block, nil
}

// Exported wrappers for chain tip setters.
func (db *DB) SetTipHeight(height uint64) error {
	return db.setTipHeight(height)
}
func (db *DB) SetTipHash(hash types.Hash) error {
	return db.setTipHash(hash)
}
