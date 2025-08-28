package main

import (
	"context"
	"crypto/sha256"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/iPlatinuum/Orryx/internal/api"
	"github.com/iPlatinuum/Orryx/internal/consensus"
	"github.com/iPlatinuum/Orryx/internal/crypto"
	"github.com/iPlatinuum/Orryx/internal/p2p"
	"github.com/iPlatinuum/Orryx/internal/poh"
	"github.com/iPlatinuum/Orryx/internal/state"
	"github.com/iPlatinuum/Orryx/internal/storage"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func initConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")

	if err := viper.ReadInConfig(); err != nil {
		// Use structured logging for fatal error, exit upon config load failure
		log.WithError(err).Fatal("Error reading config file")
	}
}

func init() {
	// Setup logrus globally with JSON formatter for structured logs
	log.SetFormatter(&log.JSONFormatter{})
	log.SetLevel(log.InfoLevel)
}

func main() {
	initConfig()

	log.Info("Starting Orryx node...")

	// Generate Ed25519 keypair for node account (wallet)
	nodeAcct, err := crypto.GenEd25519()
	if err != nil {
		log.WithError(err).Fatal("Failed to generate node account")
	}
	log.WithField("node_address", nodeAcct.Address.String()).Info("Node account created")

	// Initialize Proof of History (PoH) generator with genesis seed
	seed := sha256.Sum256([]byte("genesis_seed"))
	pohgen := poh.NewGenerator(seed)
	log.Info("PoH generator initialized")

	// Open leveldb storage for chain data persistence
	db, err := storage.Open("./data")
	if err != nil {
		log.WithError(err).Fatal("Failed to open database")
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.WithError(err).Error("Error closing database")
		}
	}()
	log.Info("Database opened successfully")

	// Setup initial validator set with this node as sole validator
	vset := consensus.NewValidatorSet([]*consensus.Validator{
		{Address: nodeAcct.Address, PubKey: nodeAcct.PubKey, Power: 1, Stake: 100},
	})

	mempool := consensus.NewMempool()
	stateMgr := state.NewState()
	_ = stateMgr // for now unused

	engine := consensus.NewEngine(db, vset, pohgen, nodeAcct, mempool)
	peerDiscovery := p2p.NewPeerDiscovery()
	p2pManager := p2p.NewP2PManager(mempool, engine)

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start consensus engine loop with context cancellation support
	go func() {
		if err := engine.RunLoop(ctx); err != nil && err != context.Canceled {
			log.WithError(err).Error("Consensus engine error")
		}
	}()
	log.Info("Consensus engine loop started")

	// Start p2p manager message processor with graceful shutdown
	go p2pManager.HandleIncoming()
	log.Info("P2P manager started")

	// Setup and start API HTTP server asynchronously
	apiServer := api.NewAPIServer(mempool, nil, p2pManager, peerDiscovery)
	go func() {
		log.Info("Starting API server on :8080")
		if err := apiServer.Start(":8080"); err != nil {
			log.WithError(err).Fatal("API server failed")
		}
	}()

	// Block until interrupt signals received (SIGINT or SIGTERM)
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	<-sigs

	// Signal received, cancel context to stop subsystems gracefully
	log.Info("Shutdown signal received, shutting down gracefully...")
	cancel()

	// Sleep briefly to allow goroutines to exit cleanly before process terminates
	time.Sleep(time.Second)
}
