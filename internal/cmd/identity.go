package cmd

import (
	"fmt"

	"github.com/alrayyes/hush-hush-cli/internal/cli"
	"github.com/alrayyes/hush-hush-cli/internal/render"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newIdentityCmd(v *viper.Viper) *cobra.Command {
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "identity",
		Short: "Print the owner's escrowed public key",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config(v, true)
			if err != nil {
				return err
			}

			identity, err := cli.OwnerIdentity(cmd.Context(), cfg)
			if err != nil {
				return fmt.Errorf("identity: %w", err)
			}

			if asJSON {
				return render.IdentityJSON(cmd.OutOrStdout(), identity)
			}

			return render.IdentityLine(cmd.OutOrStdout(), identity)
		},
	}

	cmd.Flags().BoolVar(&asJSON, "json", false, "print the raw JSON object instead of the key")

	return cmd
}
