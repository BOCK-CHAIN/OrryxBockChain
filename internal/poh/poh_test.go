package poh

import (
	"crypto/sha256"
	"testing"
)

func TestPoHChain(t *testing.T) {
	seed := sha256.Sum256([]byte("genesis_seed"))
	gen := NewGenerator(seed)

	tick1 := gen.NextTick()
	tick2 := gen.NextTick()
	tick3 := gen.NextTick()

	if err := VerifyTick(tick1, tick2); err != nil {
		t.Fatal("Tick2 verify failed:", err)
	}
	if err := VerifyTick(tick2, tick3); err != nil {
		t.Fatal("Tick3 verify failed:", err)
	}
	t.Log("poh chain passed.")
}
