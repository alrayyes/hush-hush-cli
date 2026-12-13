package cmd

import (
	"fmt"

	"github.com/alrayyes/hush-hush-cli/internal/cli"
	"github.com/alrayyes/hush-hush-cli/internal/client"
	"github.com/alrayyes/hush-hush-cli/internal/render"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// newListCmd requires a token, unlike get: enumerating every stored object
// is a capability none of the other, id-scoped reads grant on their own,
// matching hush-hush's own GET /objects.
func newListCmd(v *viper.Viper) *cobra.Command {
	var (
		asJSON bool
		filter client.ListFilter
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List stored objects' metadata",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config(v, true)
			if err != nil {
				return err
			}

			objects, err := cli.List(cmd.Context(), cfg, filter)
			if err != nil {
				return fmt.Errorf("list: %w", err)
			}

			if asJSON {
				return render.ObjectsJSON(cmd.OutOrStdout(), objects)
			}

			return render.ObjectsTable(cmd.OutOrStdout(), objects)
		},
	}

	cmd.Flags().StringVar(&filter.Slug, "slug", "", "only the variants of this exact name (needs a hush-hush v4.1.0 server or newer)")
	cmd.Flags().StringVar(&filter.UsedBy, "used-by", "", "only objects whose used_by includes this consumer")
	cmd.Flags().StringSliceVar(&filter.Tags, "tag", nil, "only objects carrying this tag (repeatable, or comma-separated; all must match)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the raw JSON array instead of a table")

	return cmd
}
