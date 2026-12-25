package ui

import (
	"strings"

	"github.com/bim-z/countryard/cmd/model"
)

// Explain converts a flash failure into an actionable plain-language message.
func Explain(result model.Result, err error) string {
	var lines []string
	if result.Message != "" {
		lines = append(lines, result.Message)
	}
	if err != nil {
		text := err.Error()
		switch {
		case strings.Contains(text, "permission denied"):
			lines = append(lines, "Permission denied. Run with the rights needed to write to this device, then try again.")
		case strings.Contains(text, "no such file") || strings.Contains(text, "device or resource busy"):
			lines = append(lines, "The target is no longer available. Check that it is connected, then try again.")
		case strings.Contains(text, "not a supported isohybrid"):
			lines = append(lines, text+" Only isohybrid images are supported.")
		default:
			lines = append(lines, text)
		}
	}
	if result.TargetUnusable {
		lines = append(lines, "The target may be unusable and must be flashed again before use.")
	}
	return strings.Join(lines, " ")
}
