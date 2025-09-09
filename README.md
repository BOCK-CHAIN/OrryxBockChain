# BOCK Blockchain

A production-ready Proof-of-Stake blockchain built on CometBFT (Tendermint Core) with PoH-like timing, written in Go with Python SDK and tools.

## Features

- Consensus: CometBFT v0.38.10 (Tendermint Core)
- ABCI++: Full ABCI++ application interface implementation
- Transaction Types: Transfer, StakeBond, StakeUnbond, RegisterValidator, ContractDeploy, ContractCall
- Storage: LevelDB with abstract storage interface + in-memory mock for testing
- Cryptography: ed25519 signing and verification
- Mempool: Transaction validation, deduplication, and nonce management
- REST API: Health endpoints and future query support
- Production Ready: Structured logging, graceful shutdown, configuration management


## Quick Start

### Prerequisites

- Go 1.22+
- Docker & Docker Compose
- CometBFT v0.38.10

### 1. Clone and Build

```bash
git clone <your-repo-url>
cd bock

# Build the ABCI application
make build-app

# Or build manually
cd app && go build -o ../bock-app . 
```

### 2. Run Single Node

```bash
# Start the ABCI application
./bock-app

# In a new terminal, test health endpoint
curl http://localhost:<random-port>/health
# Response: {"status":"healthy"}
```

### 3.Run Development Network

```bash
# Start 4-validator devnet with Docker Compose
make devnet-up

# Check status
docker-compose ps

# View logs
docker-compose logs node0
```

### 4. Test the Application
```bash
# Run all tests
cd app
go test -v ./...

# Run specific test suites
go test -v ./state/...
go test -v ./types/...
go test -v ./storage/...
```

## Network Configurations

### PORTS:
- ABCI Server: 26658 (Application ↔ CometBFT)
- RPC Server: 26657 (Client queries)
- P2P: 26656 (Node communication)
- Prometheus: 26660 (Metrics)
- HTTP Health: Random port (Health checks)

### DevNet Validators:
- Node0: Ports 26657, 26656, 26660
- Node1: Ports 26658, 26661, 26662
- Node2: Ports 26659, 26663, 26664
- Node3: Ports 26660, 26665, 26666

## Configuration

### Environment Variables
```bash
export BOCK_LOG_LEVEL="debug"    # Log level: debug, info, warn, error
export BOCK_DATA_DIR="./data"    # Data directory for storage
export BOCK_HTTP_PORT="8080"     # HTTP health port (0 for random)
```

### Config File (config.toml)
```toml
log_level = "info"
data_dir = "data"
```
## Configuration

### Check Application Health
```bash
curl http://localhost:8080/health
```
### Query Account Balance
```bash
curl http://localhost:26657/abci_query?path="balance&data=<address>"
```

### Send Transaction (Go example)
```go
tx := types.NewTransaction(types.TxTypeTransfer, fromAddress)
tx.To = toAddress
tx.Amount = 1000
tx.Fee = 10
tx.Nonce = currentNonce
```
## Testing

### Run Test Suite
```bash
# Complete test suite
make test

# Or manually
cd app && go test -v ./...
```

### Test Coverage
```bash
cd app && go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Docker Deployment

### Build Docker Image
```bash
docker build -t bock-app -f Dockerfile.app .
```

### Run with Docker
```bash
docker run -p 26658:26658 -p 8080:8080 bock-app
```

### Docker Compose DevNet
```bash
# Start full network
make devnet-up

# Stop network
make devnet-down

# Clean everything
make clean
```

## Troubleshooting

### Common Issues:
- Port conflicts: Use make clean and restart
- Import errors: Run go mod tidy in /app directory
- LevelDB issues: Use mock storage for development (storage.NewMockStore())
- CometBFT connection: Verify ABCI server is running on port 26658

### Logs and Debugging:
```bash
export BOCK_LOG_LEVEL=debug
./bock-app

docker-compose logs node0
docker-compose logs bock-app
```
