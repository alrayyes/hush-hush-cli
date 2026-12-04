// Package seal wraps age encryption for the writer's side of hush-hush:
// value in, ciphertext out, no server or CLI process ever holding a
// private key (openspec/changes/secrets-object-store/design.md).
package seal

import (
	"bytes"
	"fmt"
	"strings"

	"filippo.io/age"
)

// Seal encrypts value to every one of recipientKeys independently -
// multi-recipient sealing, so a single object can serve several
// consumers, each decrypting with their own private key, rather than one
// shared key distributed to all of them.
func Seal(value []byte, recipientKeys []string) ([]byte, error) {
	recipients := make([]age.Recipient, len(recipientKeys))

	for i, key := range recipientKeys {
		r, err := parseRecipient(key)
		if err != nil {
			return nil, fmt.Errorf("parse recipient %d: %w", i, err)
		}

		recipients[i] = r
	}

	var buf bytes.Buffer

	w, err := age.Encrypt(&buf, recipients...)
	if err != nil {
		return nil, fmt.Errorf("start encryption: %w", err)
	}

	if _, err := w.Write(value); err != nil {
		return nil, fmt.Errorf("write plaintext: %w", err)
	}

	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("finish encryption: %w", err)
	}

	return buf.Bytes(), nil
}

// parseRecipient reads an age public key of either kind: a post-quantum hybrid
// one (age1pq1...) or an X25519 one (age1...), which age 1.4.0 deprecates but
// consumers still hold. The prefix picks the parser, so a mistyped hybrid key
// is reported by the hybrid parser rather than by an X25519 one that was never
// meant to read it.
func parseRecipient(key string) (age.Recipient, error) {
	if strings.HasPrefix(key, "age1pq1") {
		return age.ParseHybridRecipient(key) //nolint:wrapcheck // the caller adds the index
	}

	return age.ParseX25519Recipient(key) //nolint:staticcheck,wrapcheck // X25519 is still supported next to hybrid keys; the caller adds the index
}
