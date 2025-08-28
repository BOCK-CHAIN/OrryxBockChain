package consensus

import (
	"errors"

	"github.com/iPlatinuum/Orryx/internal/crypto"
	"github.com/iPlatinuum/Orryx/internal/types"
)

// Vote represents a validator’s vote on a block
type Vote struct {
	Validator types.Address
	BlockHash [32]byte
	Signature []byte
}

// VotingSet tracks votes for blocks at a given height
type VotingSet struct {
	BlockHashVotes map[[32]byte]map[string]struct{} // block hash → set of validator addr strings
	Threshold      uint64
}

// AddVote registers a vote if valid signature and validator
func (vs *VotingSet) AddVote(vote *Vote, vset *ValidatorSet) error {
	val, found := vset.Get(vote.Validator)
	if !found {
		return errors.New("validator not found")
	}
	if !crypto.VerifyTx(&types.Tx{Signature: vote.Signature}, val.PubKey, crypto.KeyTypeSecp256k1) {
		return errors.New("invalid vote signature")
	}

	votes, exists := vs.BlockHashVotes[vote.BlockHash]
	if !exists {
		votes = make(map[string]struct{})
		vs.BlockHashVotes[vote.BlockHash] = votes
	}

	votes[vote.Validator.String()] = struct{}{}
	return nil
}

// HasReachedThreshold checks if a block has enough votes to finalize
func (vs *VotingSet) HasReachedThreshold(blockHash [32]byte) bool {
	votes := vs.BlockHashVotes[blockHash]
	if votes == nil {
		return false
	}

	return uint64(len(votes)) >= vs.Threshold
}
