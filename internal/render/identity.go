package render

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/alrayyes/hush-hush-cli/internal/client"
)

// IdentityJSON prints the owner identity as JSON, `{}` with no key registered.
func IdentityJSON(out io.Writer, identity client.OwnerIdentity) error {
	if err := json.NewEncoder(out).Encode(identity); err != nil {
		return fmt.Errorf("write identity as json: %w", err)
	}

	return nil
}

// IdentityLine prints the public key, or says that there is none.
func IdentityLine(out io.Writer, identity client.OwnerIdentity) error {
	line := identity.PublicKey
	if line == "" {
		line = "no owner identity registered"
	}

	if _, err := fmt.Fprintln(out, line); err != nil {
		return fmt.Errorf("write identity: %w", err)
	}

	return nil
}
