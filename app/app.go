package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"time"

	abcitypes "github.com/cometbft/cometbft/abci/types"
	"github.com/iPlatinum/bock/app/storage"
	"go.uber.org/zap"
)

// BockApplication implements the ABCI++ Application interface
type BockApplication struct {
	abcitypes.BaseApplication
	logger *zap.Logger
	config *AppConfig
	store  storage.Store
}

// NewBockApplication creates a new ABCI++ application
func NewBockApplication(logger *zap.Logger, config *AppConfig) *BockApplication {
	store := storage.NewMockStore() // later can swap with LevelDBStore
	return &BockApplication{
		logger: logger,
		config: config,
		store:  store,
	}
}

// Info returns information about the application state
func (app *BockApplication) Info(ctx context.Context, req *abcitypes.RequestInfo) (*abcitypes.ResponseInfo, error) {
	app.logger.Info("Info request")
	return &abcitypes.ResponseInfo{
		Data:       "bock-chain",
		Version:    "0.1.0",
		AppVersion: 1,
	}, nil
}

// CheckTx validates a transaction
func (app *BockApplication) CheckTx(ctx context.Context, req *abcitypes.RequestCheckTx) (*abcitypes.ResponseCheckTx, error) {
	app.logger.Debug("CheckTx", zap.Int("tx_size", len(req.Tx)))
	return &abcitypes.ResponseCheckTx{Code: 0}, nil
}

// PrepareProposal prepares a block proposal
func (app *BockApplication) PrepareProposal(ctx context.Context, req *abcitypes.RequestPrepareProposal) (*abcitypes.ResponsePrepareProposal, error) {
	app.logger.Debug("PrepareProposal", zap.Int64("height", req.Height), zap.Int("tx_count", len(req.Txs)))
	return &abcitypes.ResponsePrepareProposal{Txs: req.Txs}, nil
}

// ProcessProposal processes a block proposal
func (app *BockApplication) ProcessProposal(ctx context.Context, req *abcitypes.RequestProcessProposal) (*abcitypes.ResponseProcessProposal, error) {
	app.logger.Debug("ProcessProposal", zap.Int64("height", req.Height), zap.Int("tx_count", len(req.Txs)))
	return &abcitypes.ResponseProcessProposal{Status: abcitypes.ResponseProcessProposal_ACCEPT}, nil
}

// FinalizeBlock processes transactions in a block (replaces DeliverTx)
func (app *BockApplication) FinalizeBlock(ctx context.Context, req *abcitypes.RequestFinalizeBlock) (*abcitypes.ResponseFinalizeBlock, error) {
	app.logger.Debug("FinalizeBlock", zap.Int64("height", req.Height), zap.Int("num_txs", len(req.Txs)))

	txResults := make([]*abcitypes.ExecTxResult, len(req.Txs))

	for i, tx := range req.Txs {
		// Example: tx format "key=value"
		parts := bytes.SplitN(tx, []byte("="), 2)
		if len(parts) == 2 {
			// FIX: include ctx
			if err := app.store.Set(ctx, parts[0], parts[1]); err != nil {
				txResults[i] = &abcitypes.ExecTxResult{Code: 1, Log: err.Error()}
			} else {
				txResults[i] = &abcitypes.ExecTxResult{Code: 0}
			}
		} else {
			txResults[i] = &abcitypes.ExecTxResult{Code: 1, Log: "invalid tx format"}
		}
	}

	return &abcitypes.ResponseFinalizeBlock{
		TxResults: txResults,
		AppHash:   []byte("bock-hash"), // TODO: replace with actual state hash
	}, nil
}

// Commit commits the current state
func (app *BockApplication) Commit(ctx context.Context, req *abcitypes.RequestCommit) (*abcitypes.ResponseCommit, error) {
	app.logger.Debug("Commit")

	// FIX: CometBFT ≥0.38 removed Data field. Use RetainHeight + AppHash inside FinalizeBlock.
	return &abcitypes.ResponseCommit{
		RetainHeight: 0, // keep all history
	}, nil
}

// Query queries the application state
func (app *BockApplication) Query(ctx context.Context, req *abcitypes.RequestQuery) (*abcitypes.ResponseQuery, error) {
	app.logger.Debug("Query", zap.String("path", req.Path))

	// FIX: include ctx
	value, err := app.store.Get(ctx, []byte(req.Path))
	if err != nil {
		return &abcitypes.ResponseQuery{Code: 1, Log: err.Error()}, nil
	}

	return &abcitypes.ResponseQuery{
		Code:  0,
		Value: value,
	}, nil
}

// StartHTTPServer starts the health check HTTP server
func (app *BockApplication) StartHTTPServer(ctx context.Context, port int) {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"healthy"}`))
	})

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: mux,
	}

	go func() {
		app.logger.Info("Starting HTTP server", zap.Int("port", port))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			app.logger.Error("HTTP server error", zap.Error(err))
		}
	}()

	// Wait for context cancellation for graceful shutdown
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		app.logger.Error("HTTP server shutdown error", zap.Error(err))
	}
}
