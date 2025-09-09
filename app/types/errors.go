package types

import "fmt"

// Transaction errors
var (
	ErrInvalidTx           = fmt.Errorf("invalid transaction")
	ErrInvalidSignature    = fmt.Errorf("invalid signature")
	ErrInsufficientBalance = fmt.Errorf("insufficient balance")
	ErrInvalidNonce        = fmt.Errorf("invalid nonce")
	ErrInvalidAmount       = fmt.Errorf("invalid amount")
	ErrTxExpired           = fmt.Errorf("transaction expired")
	ErrDuplicateTx         = fmt.Errorf("duplicate transaction")
	ErrUnknownTxType       = fmt.Errorf("unknown transaction type")
	ErrValidatorNotFound   = fmt.Errorf("validator not found")
	ErrStakingDisabled     = fmt.Errorf("staking not enabled")
	ErrContractNotFound    = fmt.Errorf("contract not found")
	ErrContractExecution   = fmt.Errorf("contract execution failed")
)

// Application error codes
const (
	CodeOK             uint32 = 0
	CodeInvalidTx      uint32 = 1
	CodeInvalidSig     uint32 = 2
	CodeInsufficient   uint32 = 3
	CodeInvalidNonce   uint32 = 4
	CodeUnknownTxType  uint32 = 5
	CodeValidatorError uint32 = 6
	CodeContractError  uint32 = 7
	CodeInternalError  uint32 = 8
)

// ErrorToCode converts application error to ABCI error code
func ErrorToCode(err error) uint32 {
	switch err {
	case nil:
		return CodeOK
	case ErrInvalidTx, ErrInvalidAmount, ErrTxExpired:
		return CodeInvalidTx
	case ErrInvalidSignature:
		return CodeInvalidSig
	case ErrInsufficientBalance:
		return CodeInsufficient
	case ErrInvalidNonce, ErrDuplicateTx:
		return CodeInvalidNonce
	case ErrUnknownTxType:
		return CodeUnknownTxType
	case ErrValidatorNotFound, ErrStakingDisabled:
		return CodeValidatorError
	case ErrContractNotFound, ErrContractExecution:
		return CodeContractError
	default:
		return CodeInternalError
	}
}
