.PHONY: build test devnet-up devnet-down clean build-app

# Build the project
build: build-app

# Build the ABCI application
build-app:
	@echo "Building BOCK ABCI application..."
	cd app && go build -o ../bock-app .

# Run tests
test:
	@echo "Running tests..."
	cd app && go test ./...

# Start the development network
devnet-up:
	@echo "Starting development network..."
	docker-compose up -d

# Stop the development network
devnet-down:
	@echo "Stopping development network..."
	docker-compose down

# Clean up generated files
clean:
	@echo "Cleaning up..."
	docker-compose down -v
	rm -rf nodes/node*/data
	rm -f bock-app

# Check if Docker is running
docker-check:
	@echo "Checking Docker status..."
	docker info