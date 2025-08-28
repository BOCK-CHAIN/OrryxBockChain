BINARY=node
BUILD_DIR=build

all:build

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/node

run: build
	./$(BUILD_DIR)/$(BINARY)

docker-build:
	docker build -t Orryx/node:latest .

clean:
	rm -rf $(BUILD_DIR)