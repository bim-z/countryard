package flash

import (
	"fmt"
	"os"
	"strings"

	prog "github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"

	"github.com/bim-z/countryard/cmd/device"
	"github.com/bim-z/countryard/cmd/image"
	"github.com/bim-z/countryard/cmd/ui"
)

type notice struct {
	job    Job
	result Result
	err    error
}

type screen struct {
	bar     prog.Model
	updates <-chan notice
	done    bool
	result  Result
	err     error
}

func (s screen) Init() tea.Cmd {
	return func() tea.Msg {
		return <-s.updates
	}
}

func (s screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch val := msg.(type) {
	case tea.KeyMsg:
		if val.String() == "ctrl+c" {
			return s, tea.Quit
		}
	case notice:
		if val.result.State == Succeeded || val.result.State == Failed || val.err != nil {
			s.done = true
			s.result = val.result
			s.err = val.err
			return s, tea.Quit
		}
		percent := 0.0
		if val.job.TotalBytes > 0 {
			percent = float64(val.job.BytesWritten) / float64(val.job.TotalBytes)
		}
		return s, s.bar.SetPercent(percent)
	}
	return s, nil
}

func (s screen) View() string {
	if s.done {
		return ""
	}
	return fmt.Sprintf("Flashing...\n%s", s.bar.View())
}

// Interactive walks the three-decision flow and shows native progress.
func Interactive() error {
	drives, err := device.List()
	if err != nil {
		return fmt.Errorf("cannot list removable drives: %w", err)
	}
	if len(drives) == 0 {
		fmt.Fprintln(os.Stdout, "No removable drive detected. Insert an SD card or USB flash drive and try again.")
		return nil
	}

	path := ""
	id := ""
	var options []huh.Option[string]
	for _, drive := range drives {
		label := fmt.Sprintf("%s (%s) - %s", drive.Name, ui.Size(drive.SizeBytes), drive.Identifier)
		options = append(options, huh.NewOption(label, drive.Identifier))
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Image file (isohybrid only)").
				Value(&path).
				Validate(func(val string) error {
					_, err := image.Validate(val)
					return err
				}),
			huh.NewSelect[string]().
				Title("Target drive").
				Options(options...).
				Value(&id),
		),
	)
	if err := form.Run(); err != nil {
		return err
	}
	target, ok := ui.Match(drives, id)
	if !ok {
		return fmt.Errorf("the selected target is no longer available")
	}
	accepted, err := ui.Confirm(target)
	if err != nil {
		return err
	}
	if !accepted {
		fmt.Fprintln(os.Stdout, "Canceled. No data was written.")
		return nil
	}
	chosen, err := image.Validate(path)
	if err != nil {
		return err
	}

	updates := make(chan notice, 16)
	program := tea.NewProgram(screen{bar: prog.New(prog.WithDefaultGradient()), updates: updates})
	go func() {
		task := Job{Image: chosen, Target: target, State: AwaitingConfirmation}
		result, err := Run(task, func(cur Job) {
			updates <- notice{job: cur}
		})
		updates <- notice{job: task, result: result, err: err}
	}()
	final, err := program.Run()
	if err != nil {
		return err
	}
	return report(ui.Explain(final.(screen).result, final.(screen).err), os.Stdout)
}

func report(message string, output *os.File) error {
	if message == "" {
		return nil
	}
	rendered, err := ui.Render(message)
	if err != nil {
		rendered = message
	}
	_, err = fmt.Fprintln(output, strings.TrimSpace(rendered))
	return err
}
