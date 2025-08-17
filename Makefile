BINARY_NAME := load_balance
BINARY_DIR := bin

.PHONY: all
all: build run

build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BINARY_DIR)
	@go build -o $(BINARY_DIR)/$(BINARY_NAME) .
	@echo "Build complete."

.PHONY: run
run: 
	@echo "Running $(BINARY_NAME)..."
	@$(BINARY_DIR)/$(BINARY_NAME)

.PHONY: clean
clean:
	@echo "Cleaning up..."
	@rm $(BIN_DIR)/$(BINARY_NAME)

