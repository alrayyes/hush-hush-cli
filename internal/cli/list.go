package cli

import (
	"context"
	"fmt"

	"github.com/alrayyes/hush-hush-cli/internal/client"
)

// List returns stored objects' metadata - only those whose used_by
// includes usedBy and that carry every one of tags, when either is given.
// There's nothing to seal or unseal
// here, unlike get/inject/update.
func List(ctx context.Context, cfg Config, filter client.ListFilter) ([]client.ObjectMetadata, error) {
	cl, err := cfg.newClient()
	if err != nil {
		return nil, err
	}

	objects, err := cl.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list objects: %w", err)
	}

	return objects, nil
}
