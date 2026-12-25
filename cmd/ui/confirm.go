package ui

import (
	"fmt"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/huh"
	"github.com/dustin/go-humanize"

	"github.com/bim-z/countryard/cmd/model"
)

// Size formats a byte count for display.
func Size(bytes int64) string {
	return humanize.Bytes(uint64(bytes))
}

// Describe names the exact target for confirmation.
func Describe(target model.Drive) string {
	return fmt.Sprintf("**Target:** %s\n\n**Size:** %s\n**Device:** `%s`\n\nThis will erase everything on the target.",
		target.Name, Size(target.SizeBytes), target.Identifier)
}

// Render turns markdown into terminal-styled plain text.
func Render(markdown string) (string, error) {
	return glamour.Render(markdown, "auto")
}

// Confirm asks for explicit confirmation before any write.
func Confirm(target model.Drive) (bool, error) {
	ok := false
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Flash to this target?").
				Description(Describe(target)).
				Affirmative("Flash").
				Negative("Cancel").
				Value(&ok),
		),
	)
	if err := form.Run(); err != nil {
		return false, err
	}
	return ok, nil
}

// Match finds a removable drive by exact identifier.
func Match(drives []model.Drive, id string) (model.Drive, bool) {
	for _, drive := range drives {
		if drive.Identifier == id {
			return drive, true
		}
	}
	return model.Drive{}, false
}
