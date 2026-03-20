package signing

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

const keyFileName = "signing.key"

// ResolveSigningKey resolves the signing key using the following priority:
//  1. PALISADE_SIGNING_KEY environment variable
//  2. .palisade/signing.key file in the given directory
//  3. Derived from machine-id + project path
func ResolveSigningKey(dir string) ([]byte, error) {
	// 1. Environment variable
	if envKey := os.Getenv("PALISADE_SIGNING_KEY"); envKey != "" {
		return []byte(envKey), nil
	}

	// 2. Key file
	keyPath := filepath.Join(dir, ".palisade", keyFileName)
	if data, err := os.ReadFile(keyPath); err == nil && len(data) > 0 {
		return data, nil
	}

	// 3. Derived key
	return deriveKey(dir)
}

// GenerateKeyFile creates a random 32-byte signing key at .palisade/signing.key.
func GenerateKeyFile(dir string) (string, error) {
	keyDir := filepath.Join(dir, ".palisade")
	if err := os.MkdirAll(keyDir, 0755); err != nil {
		return "", fmt.Errorf("creating .palisade directory: %w", err)
	}

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", fmt.Errorf("generating random key: %w", err)
	}

	keyPath := filepath.Join(keyDir, keyFileName)
	encoded := hex.EncodeToString(key)
	if err := os.WriteFile(keyPath, []byte(encoded), 0600); err != nil {
		return "", fmt.Errorf("writing signing key: %w", err)
	}

	return keyPath, nil
}

// deriveKey creates a deterministic key from machine-id and project path.
func deriveKey(dir string) ([]byte, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		absDir = dir
	}

	machineID, err := readMachineID()
	if err != nil {
		machineID = "palisade-fallback-id"
	}

	payload := fmt.Sprintf("palisade:%s:%s", machineID, absDir)
	hash := sha256.Sum256([]byte(payload))
	return hash[:], nil
}

// readMachineID attempts to read a machine identifier.
func readMachineID() (string, error) {
	// Linux (systemd)
	if data, err := os.ReadFile("/etc/machine-id"); err == nil {
		return string(data), nil
	}
	// Linux (dbus fallback)
	if data, err := os.ReadFile("/var/lib/dbus/machine-id"); err == nil {
		return string(data), nil
	}
	// Fallback: hostname
	if hostname, err := os.Hostname(); err == nil {
		return hostname, nil
	}
	return "", fmt.Errorf("unable to read machine ID")
}
