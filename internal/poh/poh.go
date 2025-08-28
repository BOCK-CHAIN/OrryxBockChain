package poh

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
)

// Tick represents a single poh tick with its hash and count
type Tick struct {
	Count uint64   // Sequential tick number
	Hash  [32]byte // Hash output for this tick
}

// Generator for poh hash-chain
type Generator struct {
	seed  [32]byte
	count uint64
	last  [32]byte // Corrected to be a 32-byte array
}

// NewGenerator initializes a poh tick generator with a provided seed
func NewGenerator(seed [32]byte) *Generator { // Corrected type to [32]byte
	return &Generator{
		seed:  seed,
		count: 0,
		last:  seed, // Assigning the initial seed hash
	}
}

// NextTick computes the next poh tick (hash-chain step)
func (g *Generator) NextTick() Tick {
	count := g.count + 1

	var input [40]byte

	copy(input[:32], g.last[:])

	binary.BigEndian.PutUint64(input[32:], count)

	hash := sha256.Sum256(input[:])

	g.count = count
	g.last = hash

	return Tick{
		Count: count,
		Hash:  hash,
	}
}

// GetState fetches current tick number and hash
func (g *Generator) GetState() (uint64, [32]byte) { // Corrected return type
	return g.count, g.last
}

// VerifyTick checks poh continuity: Given previous tick, verifies that `tick` is valid
func VerifyTick(prevTick Tick, tick Tick) error {
	// Check if the tick count is sequential
	if tick.Count != prevTick.Count+1 {
		return errors.New("invalid poh tick: count is not sequential")
	}

	// Recompute the expected hash
	var input [40]byte
	copy(input[:32], prevTick.Hash[:])
	binary.BigEndian.PutUint64(input[32:], tick.Count)
	expected := sha256.Sum256(input[:])

	// Compare the received hash with the expected hash
	if tick.Hash != expected {
		return errors.New("invalid poh tick: hash-chain discontinuity")
	}

	return nil
}
