# Variables
BINARY_NAME=safe
MAIN_FILE=main.go

# Default target
.PHONY: all
all: build

# Build the binary
.PHONY: build
build:
	go build -o $(BINARY_NAME) $(MAIN_FILE)

# Install dependencies
.PHONY: deps
deps:
	go mod tidy

# Run the program (example usage)
.PHONY: run
run:
	go run $(MAIN_FILE)

# Clean build artifacts
.PHONY: clean
clean:
	rm -f $(BINARY_NAME)
	rm -f *.enc *.dec test.txt

# Build for multiple platforms
.PHONY: build-all
build-all:
	GOOS=linux GOARCH=amd64 go build -o $(BINARY_NAME)-linux-amd64 $(MAIN_FILE)
	GOOS=darwin GOARCH=amd64 go build -o $(BINARY_NAME)-darwin-amd64 $(MAIN_FILE)
	GOOS=darwin GOARCH=arm64 go build -o $(BINARY_NAME)-darwin-arm64 $(MAIN_FILE)
	GOOS=windows GOARCH=amd64 go build -o $(BINARY_NAME)-windows-amd64.exe $(MAIN_FILE)

# Test encryption/decryption
.PHONY: test
test: build
	echo "Testing Safe CLI tool..." > test.txt
	./$(BINARY_NAME) -e -in test.txt -out test.txt.enc -pass testpassword
	./$(BINARY_NAME) -d -in test.txt.enc -out test.txt.dec -pass testpassword
	diff test.txt test.txt.dec && echo "✓ Test passed: Encryption/Decryption successful"

# Install to system PATH
.PHONY: install
install: build
	@if [ -w /usr/local/bin ]; then \
		cp $(BINARY_NAME) /usr/local/bin/; \
		echo "✓ Installed $(BINARY_NAME) to /usr/local/bin/"; \
	else \
		echo "Installing $(BINARY_NAME) to /usr/local/bin/ (requires sudo)"; \
		sudo cp $(BINARY_NAME) /usr/local/bin/; \
		echo "✓ Installed $(BINARY_NAME) to /usr/local/bin/"; \
	fi

# Uninstall from system PATH
.PHONY: uninstall
uninstall:
	@if [ -f /usr/local/bin/$(BINARY_NAME) ]; then \
		if [ -w /usr/local/bin ]; then \
			rm /usr/local/bin/$(BINARY_NAME); \
		else \
			sudo rm /usr/local/bin/$(BINARY_NAME); \
		fi; \
		echo "✓ Removed $(BINARY_NAME) from /usr/local/bin/"; \
	else \
		echo "$(BINARY_NAME) not found in /usr/local/bin/"; \
	fi

# Help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build      - Build the binary"
	@echo "  deps       - Install/update dependencies"
	@echo "  run        - Run the program"
	@echo "  clean      - Remove build artifacts"
	@echo "  build-all  - Build for multiple platforms"
	@echo "  test       - Test encryption/decryption functionality"
	@echo "  install    - Install binary to /usr/local/bin/"
	@echo "  uninstall  - Remove binary from /usr/local/bin/"
	@echo "  help       - Show this help message"