package root

import (
	"github.com/spf13/cobra"

	"github.com/bim-z/countryard/cmd/flash"
)

// Command builds the root command and attaches the flash subcommand.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "countryard",
		Short: "Flash isohybrid OS images to SD cards and USB flash drives",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return flash.Interactive()
		},
	}
	cmd.AddCommand(flash.Command())
	return cmd
}
