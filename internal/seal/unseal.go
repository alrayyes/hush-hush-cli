package seal

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"filippo.io/age"
)

// Unseal decrypts sealed with whichever of identityKeys matches one of
// the recipients it was sealed to. age.Decrypt itself fails outright when
// none match, rather than producing corrupted output - Unseal only adds
// context to that failure, never papering over it.
func Unseal(sealed []byte, identityKeys []string) ([]byte, error) {
	identities := make([]age.Identity, len(identityKeys))

	for i, key := range identityKeys {
		id, err := parseIdentity(key)
		if err != nil {
			return nil, fmt.Errorf("parse identity %d: %w", i, err)
		}

		identities[i] = id
	}

	r, err := age.Decrypt(bytes.NewReader(sealed), identities...)
	if err != nil {
		return nil, fmt.Errorf("decrypt value: %w", err)
	}

	plaintext, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read decrypted value: %w", err)
	}

	return plaintext, nil
}

// parseIdentity reads an age private key of either kind: a post-quantum hybrid
// one (AGE-SECRET-KEY-PQ-1...) or an X25519 one (AGE-SECRET-KEY-1...). The
// prefix picks the parser, so a mistyped hybrid key is reported by the hybrid
// parser.
func parseIdentity(key string) (age.Identity, error) {
	if strings.HasPrefix(strings.ToUpper(key), "AGE-SECRET-KEY-PQ-1") {
		return age.ParseHybridIdentity(key) //nolint:wrapcheck // the caller adds the index
	}

	return age.ParseX25519Identity(key) //nolint:wrapcheck // the caller adds the index
}
