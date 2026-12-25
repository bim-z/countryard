package flash

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/bim-z/countryard/cmd/device"
	"github.com/bim-z/countryard/cmd/image"
	"github.com/bim-z/countryard/cmd/ui"
)

// Command builds the explicit non-interactive flash command.
func Command() *cobra.Command {
	confirm := ""
	cmd := &cobra.Command{
		Use:   "flash <image> <device>",
		Short: "Flash an isohybrid image to a removable drive",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			chosen, err := image.Validate(args[0])
			if err != nil {
				return err
			}
			drives, err := device.List()
			if err != nil {
				return fmt.Errorf("cannot list removable drives: %w", err)
			}
			target, ok := ui.Match(drives, args[1])
			if !ok {
				return fmt.Errorf("target %q is not a detected removable drive", args[1])
			}
			if confirm != target.Identifier {
				return fmt.Errorf("confirmation required: pass --confirm %q to erase this target", target.Identifier)
			}

			last := time.Now()
			task := Job{Image: chosen, Target: target, State: AwaitingConfirmation}
			result, err := Run(task, func(cur Job) {
				if time.Since(last) >= 2*time.Second || cur.BytesWritten >= cur.TotalBytes {
					percent := 0.0
					if cur.TotalBytes > 0 {
						percent = float64(cur.BytesWritten) * 100 / float64(cur.TotalBytes)
					}
					fmt.Fprintf(cmd.ErrOrStderr(), "Flashing: %.1f%% (%d/%d bytes)\n", percent, cur.BytesWritten, cur.TotalBytes)
					last = time.Now()
				}
			})

			message := ui.Explain(result, err)
			if rendered, rerr := ui.Render(message); rerr == nil {
				message = strings.TrimSpace(rendered)
			}
			fmt.Fprintln(cmd.OutOrStdout(), message)
			if err != nil {
				return err
			}
			if result.State != Succeeded {
				return errors.New("flash did not complete")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&confirm, "confirm", "", "exact target identifier to confirm erasing")
	_ = cmd.MarkFlagRequired("confirm")
	return cmd
}
