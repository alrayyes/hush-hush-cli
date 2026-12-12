package cli

import (
	"context"
	"fmt"

	"github.com/alrayyes/hush-hush-cli/internal/client"
)

// OwnerIdentity reads the owner's escrowed public key. It needs a write token.
func OwnerIdentity(ctx context.Context, cfg Config) (client.OwnerIdentity, error) {
	cl, err := cfg.newClient()
	if err != nil {
		return client.OwnerIdentity{}, err
	}

	identity, err := cl.OwnerIdentity(ctx)
	if err != nil {
		return client.OwnerIdentity{}, fmt.Errorf("identity: %w", err)
	}

	return identity, nil
}
