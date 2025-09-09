package state

import (
	"context"
	"testing"

	"github.com/iPlatinum/bock/app/storage"
	"github.com/iPlatinum/bock/app/types"
	"go.uber.org/zap"
)

func TestStateLifecycle(t *testing.T) {
	ctx := context.Background()
	store := storage.NewMockStore()
	logger := zap.NewNop()

	sm := NewStateManager(store, logger)

	// initialize
	if err := sm.Initialize(ctx, "test-chain"); err != nil {
		t.Fatalf("failed to initialize state: %v", err)
	}

	// get state
	st, err := sm.GetState(ctx)
	if err != nil {
		t.Fatalf("failed to get state: %v", err)
	}
	if st.BlockHeight != 0 {
		t.Errorf("expected initial block height 0, got %d", st.BlockHeight)
	}
	if st.ChainID != "test-chain" {
		t.Errorf("expected chain_id test-chain, got %s", st.ChainID)
	}

	// update state
	if err := sm.UpdateState(ctx, 5, []byte("hash")); err != nil {
		t.Fatalf("failed to update state: %v", err)
	}

	st, err = sm.GetState(ctx)
	if err != nil {
		t.Fatalf("failed to get state after update: %v", err)
	}
	if st.BlockHeight != 5 {
		t.Errorf("expected block height 5, got %d", st.BlockHeight)
	}
}

func TestAccountLifecycle(t *testing.T) {
	ctx := context.Background()
	store := storage.NewMockStore()
	logger := zap.NewNop()

	sm := NewStateManager(store, logger)

	// construct address
	addrBytes := [20]byte{}
	copy(addrBytes[:], "addr1")
	addr := types.Address(addrBytes)

	acc := types.NewAccount(addr)
	acc.Balance = 100

	// set
	if err := sm.SetAccount(ctx, acc); err != nil {
		t.Fatalf("failed to set account: %v", err)
	}

	// get
	got, err := sm.GetAccount(ctx, addr)
	if err != nil {
		t.Fatalf("failed to get account: %v", err)
	}
	if got.Balance != 100 {
		t.Errorf("expected balance 100, got %d", got.Balance)
	}

	// exists
	exists, _ := sm.AccountExists(ctx, addr)
	if !exists {
		t.Errorf("account should exist")
	}

	// total balance
	total, _ := sm.GetTotalBalance(ctx)
	if total != 100 {
		t.Errorf("expected total balance 100, got %d", total)
	}

	// delete
	if err := sm.DeleteAccount(ctx, addr); err != nil {
		t.Fatalf("failed to delete account: %v", err)
	}
	exists, _ = sm.AccountExists(ctx, addr)
	if exists {
		t.Errorf("account should not exist after delete")
	}
}
