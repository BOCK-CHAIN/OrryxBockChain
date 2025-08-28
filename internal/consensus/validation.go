package consensus

import (
	"errors"

	"github.com/iPlatinuum/Orryx/internal/crypto"
	"github.com/iPlatinuum/Orryx/internal/state"
	"github.com/iPlatinuum/Orryx/internal/types"
)

// Minimum fee constant
const MinFee = 10

// ValidateTx performs signature and full validation checks on Tx
func ValidateTx(tx *types.Tx, vset *ValidatorSet, state *state.State) error {
	if tx == nil {
		return errors.New("transaction is nil")
	}

	if tx.From == (types.Address{}) {
		return errors.New("missing From address")
	}

	if tx.Signature == nil || len(tx.Signature) == 0 {
		return errors.New("missing signature")
	}
	// Lookup validator or account public key (simplified)
	val, found := vset.Get(tx.From)
	if !found {
		return errors.New("unknown sender address")
	}

	// Verify signature with validator's pubkey & key type (assume secp256k1 here)
	if !crypto.VerifyTx(tx, val.PubKey, crypto.KeyTypeSecp256k1) {
		return errors.New("invalid signature")
	}

	sender := state.GetAccount(tx.From.Bytes())
	if sender == nil {
		return errors.New("sender account not found")
	}

	// Check nonce matches sender expected nonce
	if tx.Nonce != sender.Nonce {
		return errors.New("invalid nonce")
	}

	// Check balance covers amount + fee
	if sender.Balance < tx.Amount+tx.Fee {
		return errors.New("insufficient balance")
	}

	// Check fee meets minimum
	if tx.Fee < MinFee {
		return errors.New("fee too low")
	}

	return nil
}

// ValidateBlock verifies block header and all txs inside
func ValidateBlock(block *types.Block, prevBlock *types.Block, vset *ValidatorSet, stateMgr *state.State) error {
	if block == nil {
		return errors.New("block is nil")
	}

	// Check block height is one more than previous
	if prevBlock != nil && block.Header.Height != prevBlock.Header.Height+1 {
		return errors.New("block height is not sequential")
	}

	// Optional: Check poh tick ordering here

	// Validate proposer is in validator set
	if _, found := vset.Get(block.Header.Proposer); !found {
		return errors.New("proposer not in validator set")
	}

	// Validate transactions in block
	for _, tx := range block.Txs {
		if err := ValidateTx(tx, vset, stateMgr); err != nil {
			return err
		}
	}

	return nil
}
