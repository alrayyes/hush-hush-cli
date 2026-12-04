package seal_test

import (
	"testing"

	"filippo.io/age"
	"github.com/alrayyes/hush-hush-cli/internal/seal"
	"github.com/stretchr/testify/require"
)

func TestUnsealRecoversTheOriginalValue(t *testing.T) {
	t.Parallel()

	identity, err := age.GenerateX25519Identity() //nolint:staticcheck // these cases keep X25519 covered next to hybrid keys
	require.NoError(t, err)

	value := []byte("sealed-ciphertext-source")

	sealed, err := seal.Seal(value, []string{identity.Recipient().String()})
	require.NoError(t, err)

	plaintext, err := seal.Unseal(sealed, []string{identity.String()})
	require.NoError(t, err)
	require.Equal(t, value, plaintext)
}

func TestUnsealWithOneOfSeveralMatchingIdentities(t *testing.T) {
	t.Parallel()

	unrelated, err := age.GenerateX25519Identity() //nolint:staticcheck // these cases keep X25519 covered next to hybrid keys
	require.NoError(t, err)

	matching, err := age.GenerateX25519Identity() //nolint:staticcheck // these cases keep X25519 covered next to hybrid keys
	require.NoError(t, err)

	value := []byte("v")

	sealed, err := seal.Seal(value, []string{matching.Recipient().String()})
	require.NoError(t, err)

	plaintext, err := seal.Unseal(sealed, []string{unrelated.String(), matching.String()})
	require.NoError(t, err)
	require.Equal(t, value, plaintext)
}

func TestUnsealWithNoMatchingIdentityFailsClearly(t *testing.T) {
	t.Parallel()

	sealedTo, err := age.GenerateX25519Identity() //nolint:staticcheck // these cases keep X25519 covered next to hybrid keys
	require.NoError(t, err)

	wrongIdentity, err := age.GenerateX25519Identity() //nolint:staticcheck // these cases keep X25519 covered next to hybrid keys
	require.NoError(t, err)

	sealed, err := seal.Seal([]byte("v"), []string{sealedTo.Recipient().String()})
	require.NoError(t, err)

	_, err = seal.Unseal(sealed, []string{wrongIdentity.String()})
	require.Error(t, err)
}

func TestUnsealRejectsAMalformedIdentity(t *testing.T) {
	t.Parallel()

	_, err := seal.Unseal([]byte("irrelevant"), []string{"not-an-identity"})
	require.Error(t, err)
}

func TestUnsealWithAHybridIdentity(t *testing.T) {
	t.Parallel()

	identity, err := age.GenerateHybridIdentity()
	require.NoError(t, err)

	sealed, err := seal.Seal([]byte("pq-secret"), []string{identity.Recipient().String()})
	require.NoError(t, err)

	plaintext, err := seal.Unseal(sealed, []string{identity.String()})
	require.NoError(t, err)
	require.Equal(t, []byte("pq-secret"), plaintext)
}

func TestUnsealWithAnX25519AndAHybridIdentityListed(t *testing.T) {
	t.Parallel()

	hybrid, err := age.GenerateHybridIdentity()
	require.NoError(t, err)

	classic, err := age.GenerateX25519Identity() //nolint:staticcheck // X25519 is still supported next to hybrid keys
	require.NoError(t, err)

	sealed, err := seal.Seal([]byte("mixed"), []string{classic.Recipient().String()})
	require.NoError(t, err)

	plaintext, err := seal.Unseal(sealed, []string{hybrid.String(), classic.String()})
	require.NoError(t, err)
	require.Equal(t, []byte("mixed"), plaintext)
}

func TestUnsealReportsAMistypedHybridIdentityByTheHybridParser(t *testing.T) {
	t.Parallel()

	hybrid, err := age.GenerateHybridIdentity()
	require.NoError(t, err)

	_, err = seal.Unseal([]byte("x"), []string{hybrid.String()[:40]})
	require.ErrorContains(t, err, "parse identity 0")
	require.NotContains(t, err.Error(), "unknown type")
}
