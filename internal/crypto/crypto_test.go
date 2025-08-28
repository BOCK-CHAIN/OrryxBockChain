package crypto

import "testing"

func TestEd25519Keygen(t *testing.T) {
	acct, err := GenEd25519()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Ed25519 Address: %s", acct.Address.String())
}

func TestSecp256k1Keygen(t *testing.T) {
	acct, err := GenSecp256k1()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Secp256k1 Address: %s", acct.Address.String())
}
