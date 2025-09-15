package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"golang.org/x/crypto/pbkdf2"
	"golang.org/x/term"
)

func main() {
	var (
		encrypt   = flag.Bool("e", false, "Encrypt mode")
		decrypt   = flag.Bool("d", false, "Decrypt mode")
		inputFile = flag.String("in", "", "Input file path")
		outputFile = flag.String("out", "", "Output file path")
		text      = flag.String("text", "", "Text to encrypt/decrypt")
		password  = flag.String("pass", "", "Password for encryption/decryption (optional, will prompt if not provided)")
	)
	flag.Parse()

	if *password == "" {
		fmt.Fprint(os.Stderr, "Enter password: ")
		passwordBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nError reading password: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr)
		*password = string(passwordBytes)

		if *password == "" {
			fmt.Fprintf(os.Stderr, "Error: password cannot be empty\n")
			os.Exit(1)
		}
	}

	if !*encrypt && !*decrypt {
		fmt.Fprintf(os.Stderr, "Error: must specify either -e (encrypt) or -d (decrypt)\n")
		os.Exit(1)
	}

	if *encrypt && *decrypt {
		fmt.Fprintf(os.Stderr, "Error: cannot specify both encrypt and decrypt\n")
		os.Exit(1)
	}

	var input []byte
	var err error

	if *text != "" {
		input = []byte(*text)
	} else if *inputFile != "" {
		input, err = os.ReadFile(*inputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
			os.Exit(1)
		}
	} else {
		fmt.Fprintf(os.Stderr, "Error: must specify either -text or -in\n")
		os.Exit(1)
	}

	var output []byte

	if *encrypt {
		output, err = encryptAES(input, *password)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error encrypting: %v\n", err)
			os.Exit(1)
		}
	} else {
		output, err = decryptAES(input, *password)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error decrypting: %v\n", err)
			os.Exit(1)
		}
	}

	if *outputFile != "" {
		err = os.WriteFile(*outputFile, output, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Operation completed. Output written to %s\n", *outputFile)
	} else if *inputFile != "" {
		var defaultOutputFile string
		if *encrypt {
			defaultOutputFile = *inputFile + "_encrypted"
		} else {
			if strings.HasSuffix(*inputFile, "_encrypted") {
				defaultOutputFile = strings.TrimSuffix(*inputFile, "_encrypted")
			} else {
				defaultOutputFile = *inputFile + "_decrypted"
			}
		}

		err = os.WriteFile(defaultOutputFile, output, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Operation completed. Output written to %s\n", defaultOutputFile)
	} else {
		fmt.Print(string(output))
	}
}

func encryptAES(plaintext []byte, password string) ([]byte, error) {
	salt := make([]byte, 8)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}

	key := pbkdf2.Key([]byte(password), salt, 10000, 32, sha256.New)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	result := append([]byte("Salted__"), salt...)
	result = append(result, nonce...)
	result = append(result, ciphertext...)

	return []byte(base64.StdEncoding.EncodeToString(result)), nil
}

func decryptAES(ciphertext []byte, password string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(string(ciphertext))
	if err != nil {
		return nil, err
	}

	if len(data) < 16 || string(data[:8]) != "Salted__" {
		return nil, fmt.Errorf("invalid encrypted data format")
	}

	salt := data[8:16]
	key := pbkdf2.Key([]byte(password), salt, 10000, 32, sha256.New)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < 16+nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce := data[16 : 16+nonceSize]
	encryptedData := data[16+nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, encryptedData, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}