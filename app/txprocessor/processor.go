package txprocessor

import (
	"context"

	abcitypes "github.com/cometbft/cometbft/abci/types"
	"github.com/iPlatinum/bock/app/types"
	"go.uber.org/zap"
)

// --- State Interface ---
// This interface is implemented by state.StateManager.
// It prevents cyclic imports between state <-> txprocessor.
type State interface {
	GetAccount(ctx context.Context, addr types.Address) (*types.Account, error)
	SetAccount(ctx context.Context, account *types.Account) error
}

// TxProcessor processes transactions and updates state
type TxProcessor struct {
	state  State
	logger *zap.Logger
}

// NewTxProcessor creates a new transaction processor
func NewTxProcessor(state State, logger *zap.Logger) *TxProcessor {
	return &TxProcessor{
		state:  state,
		logger: logger,
	}
}

// ProcessTransaction processes a single transaction
func (p *TxProcessor) ProcessTransaction(ctx context.Context, tx *types.Transaction) (*abcitypes.ExecTxResult, error) {
	// Get sender account
	sender, err := p.state.GetAccount(ctx, tx.From)
	if err != nil {
		return p.errorResult(types.CodeInternalError, "failed to get sender account"), err
	}

	// Validate transaction
	if err := p.validateTransaction(ctx, tx, sender); err != nil {
		return p.errorResult(types.ErrorToCode(err), err.Error()), err
	}

	// Process based on transaction type
	switch tx.Type {
	case types.TxTypeTransfer:
		return p.processTransfer(ctx, tx, sender)
	case types.TxTypeStakeBond:
		return p.processStakeBond(ctx, tx, sender)
	case types.TxTypeStakeUnbond:
		return p.processStakeUnbond(ctx, tx, sender)
	case types.TxTypeRegisterValidator:
		return p.processRegisterValidator(ctx, tx, sender)
	case types.TxTypeContractDeploy:
		return p.processContractDeploy(ctx, tx, sender)
	case types.TxTypeContractCall:
		return p.processContractCall(ctx, tx, sender)
	default:
		return p.errorResult(types.CodeUnknownTxType, "unknown transaction type"), types.ErrUnknownTxType
	}
}

// validateTransaction validates a transaction against current state
func (p *TxProcessor) validateTransaction(ctx context.Context, tx *types.Transaction, sender *types.Account) error {
	// Basic validation
	if err := tx.Validate(); err != nil {
		return err
	}

	// Check nonce
	if tx.Nonce != sender.Nonce {
		return types.ErrInvalidNonce
	}

	// Check balance
	totalCost := tx.Amount + tx.Fee
	if sender.Balance < totalCost {
		return types.ErrInsufficientBalance
	}

	// Signature verification (placeholder - will be implemented in crypto layer)
	if len(tx.Signature) == 0 {
		return types.ErrInvalidSignature
	}

	return nil
}

// processTransfer processes a transfer transaction
func (p *TxProcessor) processTransfer(ctx context.Context, tx *types.Transaction, sender *types.Account) (*abcitypes.ExecTxResult, error) {
	if tx.To == (types.Address{}) {
		return p.errorResult(types.CodeInvalidTx, "missing recipient address"), types.ErrInvalidTx
	}

	// Get recipient account
	recipient, err := p.state.GetAccount(ctx, tx.To)
	if err != nil {
		return p.errorResult(types.CodeInternalError, "failed to get recipient account"), err
	}

	// Update balances
	totalCost := tx.Amount + tx.Fee
	sender.Balance -= totalCost
	recipient.Balance += tx.Amount

	// Increment nonce
	sender.IncrementNonce()

	// Save accounts
	if err := p.state.SetAccount(ctx, sender); err != nil {
		return p.errorResult(types.CodeInternalError, "failed to save sender account"), err
	}
	if err := p.state.SetAccount(ctx, recipient); err != nil {
		return p.errorResult(types.CodeInternalError, "failed to save recipient account"), err
	}

	p.logger.Debug("Transfer processed",
		zap.String("from", tx.From.String()),
		zap.String("to", tx.To.String()),
		zap.Uint64("amount", tx.Amount),
		zap.Uint64("fee", tx.Fee))

	return &abcitypes.ExecTxResult{
		Code:      0,
		Data:      []byte("transfer_success"),
		Log:       "transfer completed",
		GasWanted: 0,
		GasUsed:   0,
		Events:    nil,
	}, nil
}

// processStakeBond processes a stake bonding transaction
func (p *TxProcessor) processStakeBond(ctx context.Context, tx *types.Transaction, sender *types.Account) (*abcitypes.ExecTxResult, error) {
	// TODO: Implement staking logic
	return p.errorResult(types.CodeValidatorError, "staking not implemented"), types.ErrStakingDisabled
}

// processStakeUnbond processes a stake unbonding transaction
func (p *TxProcessor) processStakeUnbond(ctx context.Context, tx *types.Transaction, sender *types.Account) (*abcitypes.ExecTxResult, error) {
	// TODO: Implement unstaking logic
	return p.errorResult(types.CodeValidatorError, "staking not implemented"), types.ErrStakingDisabled
}

// processRegisterValidator processes validator registration
func (p *TxProcessor) processRegisterValidator(ctx context.Context, tx *types.Transaction, sender *types.Account) (*abcitypes.ExecTxResult, error) {
	// TODO: Implement validator registration
	return p.errorResult(types.CodeValidatorError, "validator registration not implemented"), types.ErrStakingDisabled
}

// processContractDeploy processes contract deployment
func (p *TxProcessor) processContractDeploy(ctx context.Context, tx *types.Transaction, sender *types.Account) (*abcitypes.ExecTxResult, error) {
	// TODO: Implement contract deployment
	return p.errorResult(types.CodeContractError, "contracts not implemented"), types.ErrContractExecution
}

// processContractCall processes contract execution
func (p *TxProcessor) processContractCall(ctx context.Context, tx *types.Transaction, sender *types.Account) (*abcitypes.ExecTxResult, error) {
	// TODO: Implement contract execution
	return p.errorResult(types.CodeContractError, "contracts not implemented"), types.ErrContractExecution
}

// errorResult creates an error execution result
func (p *TxProcessor) errorResult(code uint32, log string) *abcitypes.ExecTxResult {
	return &abcitypes.ExecTxResult{
		Code:      code,
		Data:      nil,
		Log:       log,
		GasWanted: 0,
		GasUsed:   0,
		Events:    nil,
	}
}
