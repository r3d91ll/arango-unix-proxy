.PHONY: build build-all clean test lint install

# Build variables
BINARY_DIR := bin
GO := go
GOFLAGS := -trimpath
LDFLAGS := -s -w

# Targets
ROPROXY := $(BINARY_DIR)/roproxy
RWPROXY := $(BINARY_DIR)/rwproxy

# Default target
all: build

# Build both proxies
build: $(ROPROXY) $(RWPROXY)

$(BINARY_DIR):
	mkdir -p $(BINARY_DIR)

$(ROPROXY): $(BINARY_DIR)
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $@ ./cmd/roproxy

$(RWPROXY): $(BINARY_DIR)
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $@ ./cmd/rwproxy

# Build for multiple platforms
build-all: build
	GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BINARY_DIR)/roproxy-linux-amd64 ./cmd/roproxy
	GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BINARY_DIR)/rwproxy-linux-amd64 ./cmd/rwproxy
	GOOS=linux GOARCH=arm64 $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BINARY_DIR)/roproxy-linux-arm64 ./cmd/roproxy
	GOOS=linux GOARCH=arm64 $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BINARY_DIR)/rwproxy-linux-arm64 ./cmd/rwproxy

# Run tests
test:
	$(GO) test -v -race ./...

# Run tests with coverage
test-coverage:
	$(GO) test -v -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

# Lint the code
lint:
	golangci-lint run ./...

# Install to GOPATH/bin
install:
	$(GO) install ./cmd/roproxy
	$(GO) install ./cmd/rwproxy

# Clean build artifacts
clean:
	rm -rf $(BINARY_DIR)
	rm -f coverage.out coverage.html

# Install systemd services (requires root)
install-systemd:
	cp examples/systemd/*.service /etc/systemd/system/
	systemctl daemon-reload
	@echo "Services installed. Enable with:"
	@echo "  sudo systemctl enable --now arango-roproxy"
	@echo "  sudo systemctl enable --now arango-rwproxy"

# Development: run read-only proxy
run-ro: $(ROPROXY)
	$(ROPROXY)

# Development: run read-write proxy
run-rw: $(RWPROXY)
	$(RWPROXY)
