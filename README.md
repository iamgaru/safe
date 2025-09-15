# Safe - Simple CLI Encryption Tool

A simple command-line tool written in Go for encrypting and decrypting files or text strings using AES-256-GCM encryption with OpenSSL-compatible formatting.

## Features

- Encrypt/decrypt files or text strings
- AES-256-GCM encryption with PBKDF2 key derivation
- OpenSSL-compatible format
- Base64 encoded output
- Command-line interface

## Installation

1. Make sure you have Go installed on your system
2. Clone or download this repository
3. Install dependencies and build:
   ```bash
   make deps
   make build
   ```

### Quick Setup with Make

The project includes a Makefile for easy building and testing:

```bash
# Install dependencies
make deps

# Build the binary
make build

# Test the functionality
make test

# Clean build artifacts
make clean

# Build for multiple platforms
make build-all

# Show all available commands
make help

# Install to system PATH
make install

# Uninstall from system PATH
make uninstall
```

## Usage

### Basic Syntax
```bash
# Using the built binary
./safe [flags]

# Or running directly with Go
go run main.go [flags]
```

### Flags

- `-e` - Encrypt mode
- `-d` - Decrypt mode
- `-text` - Text string to encrypt/decrypt
- `-in` - Input file path
- `-out` - Output file path (optional, auto-generates filename with suffix if not specified)
- `-pass` - Password for encryption/decryption (optional, will prompt securely if not provided)

### Output File Behavior

When no `-out` flag is specified:
- **File encryption**: Adds `_encrypted` suffix (e.g., `file.txt` → `file.txt_encrypted`)
- **File decryption**: Removes `_encrypted` suffix if present, otherwise adds `_decrypted` suffix
- **Text encryption/decryption**: Outputs to stdout

### Examples

#### Encrypt a text string (with password prompt)
```bash
./safe -e -text "Hello, World!"
# Enter password: [hidden input]
```

#### Encrypt a text string (with password flag)
```bash
./safe -e -text "Hello, World!" -pass mypassword
```

#### Decrypt a text string
```bash
./safe -d -text "U2FsdGVkX1..."
# Enter password: [hidden input]
```

#### Encrypt a file (auto-generates output filename)
```bash
./safe -e -in secret.txt
# Enter password: [hidden input]
# Creates: secret.txt_encrypted
```

#### Encrypt a file (specify output filename)
```bash
./safe -e -in secret.txt -out secret.txt.enc
# Enter password: [hidden input]
```

#### Decrypt a file (auto-removes _encrypted suffix)
```bash
./safe -d -in secret.txt_encrypted
# Enter password: [hidden input]
# Creates: secret.txt
```

#### Decrypt a file (specify output filename)
```bash
./safe -d -in secret.txt_encrypted -out secret_decrypted.txt
# Enter password: [hidden input]
```

## Building

### Using Make (Recommended)
```bash
make build
```

### Manual Build
```bash
go build -o safe main.go
```

### Cross-Platform Build
```bash
make build-all
```
This creates binaries for Linux, macOS (Intel & ARM), and Windows.

### System Installation

Install the binary to your system PATH so you can use `safe` from anywhere:

```bash
# Install to /usr/local/bin/ (may require sudo)
make install
```

After installation, you can use `safe` from any directory:
```bash
safe -e -in /path/to/file.txt
```

To uninstall:
```bash
make uninstall
```

## Security Notes

- Uses AES-256-GCM encryption
- PBKDF2 key derivation with 10,000 iterations
- Random salt and nonce generation for each encryption
- Compatible with OpenSSL encryption format
- **Secure password input**: Passwords are hidden when entered via prompt (not stored in shell history)
- **Recommendation**: Use the password prompt instead of `-pass` flag to avoid passwords in command history

## Requirements

- Go 1.21 or later
- golang.org/x/crypto package (automatically installed via go mod tidy)