package main

import (
	"errors"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/H5RV948/Resume_TUI/internal/resume"
	"github.com/H5RV948/Resume_TUI/internal/tui"
	"github.com/pelletier/go-toml/v2"
)

func main() {
	r, err := resume.Load("resume.toml")
	if err != nil {
		var strict *toml.StrictMissingError
		if errors.As(err, &strict) {
			fmt.Fprintln(os.Stderr, "unknown keys in resume.toml:")
			fmt.Fprintln(os.Stderr, strict.String())
		} else {
			fmt.Fprintln(os.Stderr, "error:", err)
		}
		os.Exit(1)
	}

	if err := r.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, "invalid resume.toml:")
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if _, err := tea.NewProgram(tui.New(r)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error running TUI:", err)
		os.Exit(1)
	}

}
