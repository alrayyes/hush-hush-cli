package seal_test

import (
	"bytes"
	"io"
	"testing"

	"filippo.io/age"
	"github.com/alrayyes/hush-hush-cli/internal/seal"
	"github.com/stretchr/testify/require"
)

func TestSealDecryptsWithTheMatchingIdentity(t *testing.T) {
	t.Parallel()

	identity, err := age.GenerateX25519Identity() //nolint:staticcheck // these cases keep X25519 covered next to hybrid keys
	require.NoError(t, err)

	value := []byte("sealed-ciphertext-source")

	sealed, err := seal.Seal(value, []string{identity.Recipient().String()})
	require.NoError(t, err)
	require.NotEqual(t, value, sealed)

	r, err := age.Decrypt(bytes.NewReader(sealed), identity)
	require.NoError(t, err)

	plaintext, err := io.ReadAll(r)
	require.NoError(t, err)
	require.Equal(t, value, plaintext)
}

func TestSealToMultipleRecipientsEachDecryptsIndependently(t *testing.T) {
	t.Parallel()

	first, err := age.GenerateX25519Identity() //nolint:staticcheck // these cases keep X25519 covered next to hybrid keys
	require.NoError(t, err)

	second, err := age.GenerateX25519Identity() //nolint:staticcheck // these cases keep X25519 covered next to hybrid keys
	require.NoError(t, err)

	value := []byte("shared-secret")

	sealed, err := seal.Seal(value, []string{first.Recipient().String(), second.Recipient().String()})
	require.NoError(t, err)

	for _, identity := range []*age.X25519Identity{first, second} {
		r, err := age.Decrypt(bytes.NewReader(sealed), identity)
		require.NoError(t, err)

		plaintext, err := io.ReadAll(r)
		require.NoError(t, err)
		require.Equal(t, value, plaintext)
	}
}

func TestSealRejectsAMalformedRecipient(t *testing.T) {
	t.Parallel()

	_, err := seal.Seal([]byte("v"), []string{"not-a-recipient"})
	require.Error(t, err)
}

// A consumer on a post-quantum hybrid key (alrayyes/hush-hush#1199) gets the
// same secret as one on X25519, and a value sealed to several hybrid
// recipients opens with each of them.
func TestSealToSeveralHybridRecipientsEachDecryptsIndependently(t *testing.T) {
	t.Parallel()

	first, err := age.GenerateHybridIdentity()
	require.NoError(t, err)

	second, err := age.GenerateHybridIdentity()
	require.NoError(t, err)

	value := []byte("shared-secret")

	sealed, err := seal.Seal(value, []string{first.Recipient().String(), second.Recipient().String()})
	require.NoError(t, err)

	for _, identity := range []*age.HybridIdentity{first, second} {
		r, err := age.Decrypt(bytes.NewReader(sealed), identity)
		require.NoError(t, err)

		plaintext, err := io.ReadAll(r)
		require.NoError(t, err)
		require.Equal(t, value, plaintext)
	}
}

// age refuses one file for both kinds, since a classic recipient would let a
// quantum computer read it. The caller learns that from the error, so a secret
// shared across both has to move every consumer to the same kind first.
func TestSealRefusesToMixHybridAndX25519Recipients(t *testing.T) {
	t.Parallel()

	hybrid, err := age.GenerateHybridIdentity()
	require.NoError(t, err)

	classic, err := age.GenerateX25519Identity() //nolint:staticcheck // X25519 is still supported next to hybrid keys
	require.NoError(t, err)

	_, err = seal.Seal([]byte("v"), []string{hybrid.Recipient().String(), classic.Recipient().String()})
	require.ErrorContains(t, err, "can't mix post-quantum and classic recipients")
}

func TestSealNamesTheRecipientThatIsMalformed(t *testing.T) {
	t.Parallel()

	hybrid, err := age.GenerateHybridIdentity()
	require.NoError(t, err)

	_, err = seal.Seal([]byte("v"), []string{hybrid.Recipient().String(), hybrid.Recipient().String()[:100]})
	require.ErrorContains(t, err, "parse recipient 1")
}

// The hybrid parser's own complaint reaches the caller, not an X25519 one's.
func TestSealReportsAMistypedHybridRecipientByTheHybridParser(t *testing.T) {
	t.Parallel()

	hybrid, err := age.GenerateHybridIdentity()
	require.NoError(t, err)

	_, err = seal.Seal([]byte("v"), []string{hybrid.Recipient().String()[:100]})
	require.ErrorContains(t, err, "invalid checksum")
	require.NotContains(t, err.Error(), "invalid type")
}
