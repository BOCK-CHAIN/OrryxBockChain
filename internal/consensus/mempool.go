package consensus

import (
	"sync"

	"github.com/iPlatinuum/Orryx/internal/state"
	"github.com/iPlatinuum/Orryx/internal/types"
)

// Mempool buffers unconfirmed transactions before they're put in a block
type Mempool struct {
	mtx      sync.Mutex
	pending  []*types.Tx
	stateMgr *state.State
	vset     *ValidatorSet
}

// NewMempool constructs a mempool
func NewMempool(stateMgr *state.State, vset *ValidatorSet) *Mempool {
	return &Mempool{
		pending:  make([]*types.Tx, 0, 1000),
		stateMgr: stateMgr,
		vset:     vset,
	}
}

// AddTx adds a transaction to the mempool
func (mp *Mempool) AddTx(tx *types.Tx, vset *ValidatorSet, stateMgr *state.State) error {
	if err := ValidateTx(tx, vset, stateMgr); err != nil {
		return err
	}
	mp.mtx.Lock()
	defer mp.mtx.Unlock()
	mp.pending = append(mp.pending, tx)
	return nil
}

// GetPending returns up to `max` transactions, clearing them from pool
func (mp *Mempool) GetPending(max int) []*types.Tx {
	mp.mtx.Lock()
	defer mp.mtx.Unlock()
	n := max
	if n > len(mp.pending) {
		n = len(mp.pending)
	}
	selected := append([]*types.Tx(nil), mp.pending[:n]...)
	mp.pending = mp.pending[n:]
	return selected
}

// Size of the pool
func (mp *Mempool) Size() int {
	mp.mtx.Lock()
	defer mp.mtx.Unlock()
	return len(mp.pending)
}
