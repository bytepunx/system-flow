package mcphttp

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

// credentialPrefix marks a run's credential, so that one found where it
// should not be says what it is.
const credentialPrefix = "flai-run-"

// NewCredential makes the credential flai serve hands one run, which binds a
// caller that presents it to that run (ADR-0348).
func NewCredential() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("make a run's MCP credential: read 32 random bytes: %w", err)
	}
	return credentialPrefix + base64.RawURLEncoding.EncodeToString(b), nil
}

// CredentialHash is the lowercase hex SHA-256 of a credential, surrounding
// space trimmed: what flai serve records on a run and a lookup compares.
func CredentialHash(credential string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(credential)))
	return hex.EncodeToString(sum[:])
}
