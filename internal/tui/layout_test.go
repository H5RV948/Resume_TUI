package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestLayoutFor(t *testing.T) {
	tests := []struct {
		width, height int
		want          Layout
	}{
		{100, 30, layoutFull},
		{70, 15, layoutFull},
		{69, 15, layoutCompact},
		{40, 15, layoutCompact},
		{39, 15, layoutTooSmall},
		{70, 14, layoutTooSmall},
		{50, 14, layoutTooSmall},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%dx%d", tc.width, tc.height), func(t *testing.T) {
			if got := layoutFor(tc.width, tc.height); got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestTooSmallView(t *testing.T) {
	for _, size := range [][2]int{{100, 10}, {30, 20}, {20, 5}} {
		next, _ := newTestModel(1).Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		got := ansi.Strip(next.(Model).View().Content)

		if w, h := lipgloss.Width(got), lipgloss.Height(got); w != size[0] || h != size[1] {
			t.Errorf("view is %dx%d, want %dx%d", w, h, size[0], size[1])
		}
		if !strings.Contains(got, "terminal too") || strings.Contains(got, "╭") {
			t.Errorf("want only the message at %v:\n%s", size, got)
		}
	}

	next, _ := newTestModel(1).Update(tea.WindowSizeMsg{Width: 30, Height: 10})
	next, _ = next.Update(tea.WindowSizeMsg{Width: 90, Height: 30})
	if got := next.(Model).View().Content; !strings.Contains(got, "╭") {
		t.Error("growing the terminal should bring the full layout back")
	}
}

func TestTabsView(t *testing.T) {
	tests := []struct {
		section Section
		want    string
	}{
		{sectionAbout, "ABOUT · experience ›"},
		{sectionExperience, "‹ about · EXPERIENCE · projects ›"},
		{sectionContact, "‹ skills · CONTACT"},
	}
	for _, tc := range tests {
		t.Run(tc.section.String(), func(t *testing.T) {
			if got := ansi.Strip(newTestModel(1).setSection(tc.section).tabsView()); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCompactView(t *testing.T) {
	for _, width := range []int{40, 69} {
		for _, keys := range [][]string{nil, {"G"}} {
			m := press(longModel(t, width, 15), keys...)
			got := ansi.Strip(m.View().Content)

			if w, h := lipgloss.Width(got), lipgloss.Height(got); w != width || h != 15 {
				t.Errorf("view is %dx%d, want %dx15:\n%s", w, h, width, got)
			}
			if !strings.Contains(got, "EXPERIENCE") || strings.Count(got, "╭") != 1 {
				t.Errorf("want tabs and a single pane:\n%s", got)
			}
		}
	}
}

func compactModel(t *testing.T, projects int) Model {
	t.Helper()
	next, _ := newTestModel(projects).Update(tea.WindowSizeMsg{Width: 69, Height: 20})
	return next.(Model)
}

func TestCompactKeys(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		want state
	}{
		{"starts on the panel", nil, state{Focus: focusPanel, Section: sectionAbout}},
		{"h stops at the first section", []string{"h", "left"}, state{Focus: focusPanel, Section: sectionAbout}},
		{"l stops at the last section", []string{"l", "l", "l", "l", "l", "right"}, state{Focus: focusPanel, Section: sectionContact}},
		{"tab does nothing", []string{"tab"}, state{Focus: focusPanel, Section: sectionAbout}},
		{"esc outside a detail does nothing", []string{"l", "l", "esc"}, state{Focus: focusPanel, Section: sectionProjects}},
		{"enter opens a project", []string{"l", "l", "j", "enter"}, state{Focus: focusPanel, Section: sectionProjects, InDetail: true, Project: 1}},
		{"esc goes from detail to list", []string{"l", "l", "j", "enter", "esc"}, state{Focus: focusPanel, Section: sectionProjects, Project: 1}},
		{"l leaves a detail", []string{"l", "l", "j", "enter", "l"}, state{Focus: focusPanel, Section: sectionSkills, Project: 1}},
		{"h leaves a detail", []string{"l", "l", "enter", "h"}, state{Focus: focusPanel, Section: sectionExperience}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := stateOf(press(compactModel(t, 3), tc.keys...)); got != tc.want {
				t.Errorf("after %q\n got: %+v\nwant: %+v", tc.keys, got, tc.want)
			}
		})
	}

	if _, cmd := compactModel(t, 1).Update(keyMsg("q")); cmd == nil {
		t.Error("q should quit in compact too")
	}
}

func TestCompactHelp(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		want string
	}{
		{"section", nil, "h/l section   j/k scroll   q quit"},
		{"project list", []string{"l", "l"}, "h/l section   j/k move   enter open   q quit"},
		{"project detail", []string{"l", "l", "enter"}, "h/l section   j/k scroll   esc back   q quit"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ansi.Strip(press(compactModel(t, 2), tc.keys...).helpView()); got != tc.want {
				t.Errorf("\n got: %q\nwant: %q", got, tc.want)
			}
		})
	}
}
