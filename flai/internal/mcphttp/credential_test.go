package mcphttp

import (
	"encoding/base64"
	"regexp"
	"strings"
	"testing"
)

func TestNewCredential(t *testing.T) {
	a, err := NewCredential()
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewCredential()
	if err != nil {
		t.Fatal(err)
	}
	if a == b {
		t.Errorf("two credentials are the same: %s", a)
	}
	for _, c := range []string{a, b} {
		encoded, ok := strings.CutPrefix(c, "flai-run-")
		if !ok {
			t.Errorf("a credential says what it is: %s", c)
			continue
		}
		raw, err := base64.RawURLEncoding.DecodeString(encoded)
		if err != nil || len(raw) != 32 {
			t.Errorf("a credential is 32 random bytes, URL-safe: %s decodes to %d bytes, %v", c, len(raw), err)
		}
	}
}

func TestCredentialHash(t *testing.T) {
	h := CredentialHash("flai-run-abc")
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(h) {
		t.Errorf("the hash is 64 lowercase hex digits: %s", h)
	}
	if got := CredentialHash("  flai-run-abc\n"); got != h {
		t.Errorf("surrounding space is not the credential's: %s, want %s", got, h)
	}
	if CredentialHash("flai-run-abd") == h {
		t.Error("two credentials hash alike")
	}
}
