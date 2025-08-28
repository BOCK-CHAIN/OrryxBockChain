package consensus

import (
	"context"
	"time"

	"github.com/iPlatinuum/Orryx/internal/crypto"
	"github.com/iPlatinuum/Orryx/internal/poh"
	"github.com/iPlatinuum/Orryx/internal/state"
	"github.com/iPlatinuum/Orryx/internal/storage"
	"github.com/iPlatinuum/Orryx/internal/types"
	log "github.com/sirupsen/logrus"
)

// Engine runs block processing and consensus loop
type Engine struct {
	db          *storage.DB
	stateMgr    *state.State
	Validators  *ValidatorSet
	PoHGen      *poh.Generator
	NodeAccount *crypto.Account // this node's keys
	Mempool     *Mempool
}

func NewEngine(
	db *storage.DB,
	stateMgr *state.State,
	vset *ValidatorSet,
	pohgen *poh.Generator,
	nodeAcct *crypto.Account,
	mempool *Mempool,
) *Engine {
	return &Engine{
		db:          db,
		stateMgr:    stateMgr,
		Validators:  vset,
		PoHGen:      pohgen,
		NodeAccount: nodeAcct,
		Mempool:     mempool,
	}
}

// RunLoop launches a block production loop (single-node naive mode)
func (e *Engine) RunLoop(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			log.Info("Consensus engine loop shutting down gracefully")
			return ctx.Err()
		default:
			tick := e.PoHGen.NextTick()

			header := types.BlockHeader{
				// Fill in other necessary header fields...
				Height: tick.Count,
				// ...
			}

			block := &types.Block{
				Header: header,
				Txs:    e.Mempool.GetPending(100),
			}

			blockBytes := types.SerializeBlock(block)
			sig, err := e.NodeAccount.SignTx(&types.Tx{Signature: blockBytes})
			if err != nil {
				log.WithError(err).Error("Failed to sign block")
				continue
			}
			block.Header.Signature = sig

			if err := e.db.SaveBlock(header.Height, block); err != nil {
				log.WithError(err).Errorf("Failed to save block at height %d", header.Height)
			}

			select {
			case <-time.After(2 * time.Second):
				// Continue next iteration
			case <-ctx.Done():
				log.Info("Consensus engine loop shutting down during sleep")
				return ctx.Err()
			}
		}
	}
}

func (e *Engine) CommitBlock(block *types.Block) error {
	// Apply each transaction in the block to the state manager
	for _, tx := range block.Txs {
		if err := e.stateMgr.ApplyTx(tx); err != nil {
			return err
		}
	}

	// Save the block persistently
	if err := e.db.SaveBlock(block.Header.Height, block); err != nil {
		return err
	}

	// Update the chain tip information in storage
	if err := e.db.SetTipHeight(block.Header.Height); err != nil {
		return err
	}

	if err := e.db.SetTipHash(block.Hash()); err != nil {
		return err
	}

	// Optionally update internal state manager
	//e.stateMgr.SetTipHeight(block.Header.Height)
	//e.stateMgr.SetTipHash(block.Hash())

	// Notify other systems or subsystems if applicable (e.g., event bus)
	return nil
}

func (e *Engine) GetLatestBlock() (*types.Block, error) {
	height, err := e.db.GetTipHeight()
	if err != nil {
		return nil, err
	}

	block, err := e.db.GetBlock(height)
	if err != nil {
		return nil, err
	}

	return block, nil
}
