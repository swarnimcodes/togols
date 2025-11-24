# Binary name
BINARY_NAME=togols
VERSION=0.0.1-alpha

# Build variables
GOOS=linux
GOARCH=amd64
CGO_ENABLED=0

# Build flags for release (strip debug info and reduce binary size)
LDFLAGS=-ldflags="-s -w"

# Default target
.PHONY: all
all: build

# Build release version for AMD64 Linux
.PHONY: build
build:
	GOOS=$(GOOS) GOARCH=$(GOARCH) CGO_ENABLED=$(CGO_ENABLED) go build $(LDFLAGS) -o $(BINARY_NAME)_$(GOOS)_$(GOARCH)_v$(VERSION) .

# Clean build artifacts
.PHONY: clean
clean:
	rm -f $(BINARY_NAME)_$(GOOS)_$(GOARCH)_v$(VERSION)

# Run the application
.PHONY: run
run: build
	./$(BINARY_NAME)_$(GOOS)_$(GOARCH)_v$(VERSION)

# Build and display binary info
.PHONY: info
info: build
	@echo "Binary: $(BINARY_NAME)_$(GOOS)_$(GOARCH)_v$(VERSION)"
	@echo "Size: $$(du -h $(BINARY_NAME)_$(GOOS)_$(GOARCH)_v$(VERSION) | cut -f1)"
	@file $(BINARY_NAME)_$(GOOS)_$(GOARCH)_v$(VERSION)
