package consensus

import (
	"errors"
	"github.com/iPlatinuum/Orryx/internal/types"
)

// Chain stores blocks by height for quick access
type Chain struct {
	blocks map[uint64]*types.Block
	tip    *types.Block
}

func NewChain() *Chain {
	return &Chain{
		blocks: make(map[uint64]*types.Block),
		tip:    nil,
	}
}

// AddBlock adds a new block to the chain (assumes validation done)
func (c *Chain) AddBlock(block *types.Block) error {
	if block == nil {
		return errors.New("block is nil")
	}

	// Check if block already present
	if _, exists := c.blocks[block.Header.Height]; exists {
		return errors.New("block height already exists in chain")
	}

	// If no tip, set this as genesis
	if c.tip == nil {
		c.tip = block
		c.blocks[block.Header.Height] = block
		return nil
	}

	// Check if block links to current tip
	if block.Header.PrevHash != c.tip.Header.Hash() {
		// This is a forked block, handle reorg
		return c.handleFork(block)
	}

	// Append block normally
	c.blocks[block.Header.Height] = block
	c.tip = block
	return nil
}

// handleFork determines if new block causes chain reorg
func (c *Chain) handleFork(newBlock *types.Block) error {
	// Simple longest fork rule: accept if new chain is longer
	// Here: accept new block if height > tip.height (simplified)
	if newBlock.Header.Height > c.tip.Header.Height {
		// Reorg: rollback current tip, apply new blocks to new tip
		// Implement rollback/apply state changes here (omitted for brevity)

		c.blocks[newBlock.Header.Height] = newBlock
		c.tip = newBlock
		return nil
	}
	// Otherwise ignore shorter or equal fork
	return errors.New("fork shorter than current chain")
}
