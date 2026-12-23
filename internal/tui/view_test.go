package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/H5RV948/Resume_TUI/internal/resume"
)

func TestHeaderView(t *testing.T) {
	tests := []struct {
		name    string
		tagline string
		want    string
	}{
		{name: "with tagline", tagline: "security eng", want: "Ada · security eng"},
		{name: "without tagline", want: "Ada"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := New(&resume.Resume{Personal: resume.Personal{Name: "Ada", Tagline: tc.tagline}})
			if got := ansi.Strip(m.headerView()); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSidebarView(t *testing.T) {
	got := ansi.Strip(press(newTestModel(1), "j").sidebarView(10))

	for _, want := range []string{"  about", "▌ experience", "  projects", "  skills", "  contact"} {
		if !strings.Contains(got, want) {
			t.Errorf("sidebar is missing %q:\n%s", want, got)
		}
	}
	if n := strings.Count(got, "▌"); n != 1 {
		t.Errorf("got %d selected items, want 1:\n%s", n, got)
	}
}

func TestViewSize(t *testing.T) {
	tests := []struct {
		name                  string
		width, height, margin int
	}{
		{"fills the terminal", 90, 30, 0},
		{"exactly the max width", 100, 30, 0},
		{"centered when wider", 140, 30, 20},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			next, _ := newTestModel(1).Update(tea.WindowSizeMsg{Width: tc.width, Height: tc.height})
			got := ansi.Strip(next.(Model).View().Content)

			if w, h := lipgloss.Width(got), lipgloss.Height(got); w != tc.width || h != tc.height {
				t.Errorf("view is %dx%d, want %dx%d", w, h, tc.width, tc.height)
			}

			top := strings.Split(got, "\n")[1]
			pad := strings.Repeat(" ", tc.margin)
			if !strings.HasPrefix(top, pad+"╭") || !strings.HasSuffix(top, "╮"+pad) {
				t.Errorf("want a margin of %d on each side, got %q", tc.margin, top)
			}
		})
	}
}

func TestHelpView(t *testing.T) {
	const scrollHelp = "j/k scroll   g top   esc back   tab switch pane   q quit"

	tests := []struct {
		name string
		keys []string
		want string
	}{
		{"sidebar", nil, "j/k move   enter open   tab switch pane   q quit"},
		{"panel", []string{"l"}, scrollHelp},
		{"project list", []string{"j", "j", "l"}, "j/k move   enter open   esc back   tab switch pane   q quit"},
		{"project detail", []string{"j", "j", "l", "enter"}, scrollHelp},
		{"sidebar with a detail open", []string{"j", "j", "l", "enter", "tab"}, "j/k move   enter open   tab switch pane   q quit"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ansi.Strip(press(newTestModel(2), tc.keys...).helpView())
			if got != tc.want {
				t.Errorf("\n got: %q\nwant: %q", got, tc.want)
			}
		})
	}
}
