package tui

import (
	"fmt"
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
	const scrollHelp = "j/k scroll   g top   G bottom   esc back   tab switch pane   q quit"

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

func longModel(t *testing.T, width, height int) Model {
	t.Helper()
	bullets := make([]string, 40)
	for i := range bullets {
		bullets[i] = fmt.Sprintf("bullet-%02d", i)
	}
	m := New(&resume.Resume{Experience: []resume.Experience{{Organization: "Acme", Bullets: bullets}}})
	next, _ := m.setSection(sectionExperience).Update(tea.WindowSizeMsg{Width: width, Height: height})
	return next.(Model)
}

func TestScroll(t *testing.T) {
	m := press(longModel(t, 90, 20), "l")

	if got := ansi.Strip(m.View().Content); !strings.Contains(got, "Acme") || strings.Contains(got, "bullet-39") {
		t.Errorf("want the top of the content:\n%s", got)
	}

	m = press(m, "G")
	got := ansi.Strip(m.View().Content)
	if strings.Contains(got, "Acme") || !strings.Contains(got, "bullet-39") {
		t.Errorf("G should show the bottom:\n%s", got)
	}
	if w, h := lipgloss.Width(got), lipgloss.Height(got); w != 90 || h != 20 {
		t.Errorf("view is %dx%d, want 90x20", w, h)
	}

	bottom := m.scroll
	if m = press(m, "j", "j", "k"); m.scroll != bottom-1 {
		t.Errorf("scroll = %d, want %d: j must stop at the bottom", m.scroll, bottom-1)
	}
	if m = press(m, "g"); m.scroll != 0 {
		t.Errorf("g should go to the top, scroll = %d", m.scroll)
	}
}

func TestResizeClampsScroll(t *testing.T) {
	m := press(longModel(t, 90, 20), "l", "G")
	next, _ := m.Update(tea.WindowSizeMsg{Width: 90, Height: 100})
	if got := next.(Model).scroll; got != 0 {
		t.Errorf("scroll = %d after everything fits, want 0", got)
	}
}

func TestViewBeforeFirstResize(t *testing.T) {
	for s := sectionAbout; s <= sectionContact; s++ {
		newTestModel(2).setSection(s).View() // must not panic at 0x0
	}
}

func TestScrollbar(t *testing.T) {
	m := press(longModel(t, 90, 20), "l")
	last := m.maxScroll()
	_, height := m.contentSize()

	tests := []struct {
		name        string
		scroll, row int
	}{
		{"top", 0, 0},
		{"middle", last / 2, (last / 2) * (height - 1) / last},
		{"bottom", last, height - 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m.scroll = tc.scroll
			lines := strings.Split(ansi.Strip(m.View().Content), "\n")
			for i, line := range lines {
				// header, top border and top padding come before the content
				if got, want := strings.HasSuffix(line, "▐ │"), i == tc.row+3; got != want {
					t.Errorf("line %d: thumb = %v, want %v: %q", i, got, want, line)
				}
			}
		})
	}

	if got := longModel(t, 90, 100).scrollbarView(); got != "" {
		t.Errorf("no thumb expected when everything fits, got %q", got)
	}
}
