package consensus

import (
	"github.com/iPlatinuum/Orryx/internal/types"
	"testing"
)

func makeAddr(seed byte) types.Address {
	var a types.Address
	for i := 0; i < 20; i++ {
		a[i] = seed
	}
	return a
}

func TestValidatorSet(t *testing.T) {
	vs := NewValidatorSet([]*Validator{})
	addr1, addr2 := makeAddr(1), makeAddr(2)

	vs.AddStake(addr1, []byte("pk1"), 100)
	vs.AddStake(addr2, []byte("pk2"), 200)
	t.Logf("Set: %+v", vs.Validators)

	vs.Slash(addr1, 25)
	t.Logf("After Slash: %v", vs.Validators[addr1.String()].Stake)

	vs.Remove(addr2)
	if _, found := vs.Get(addr2); found {
		t.Fatal("Failed to remove validator")
	}

	prop := vs.Proposer(0)
	if prop == nil || prop.Address != addr1 {
		t.Fatal("Proposer logic bad")
	}
}
