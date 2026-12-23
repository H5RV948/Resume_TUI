package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/H5RV948/Resume_TUI/internal/resume"
)

type state struct {
	Focus    Focus
	Section  Section
	InDetail bool
	Project  int
	Scroll   int
}

func stateOf(m Model) state {
	return state{m.focus, m.section, m.inDetail, m.selectedProject, m.scroll}
}

func newTestModel(projects int) Model {
	return New(&resume.Resume{Projects: make([]resume.Project, projects)})
}

var specialKeys = map[string]tea.KeyPressMsg{
	"up":     {Code: tea.KeyUp},
	"down":   {Code: tea.KeyDown},
	"left":   {Code: tea.KeyLeft},
	"right":  {Code: tea.KeyRight},
	"enter":  {Code: tea.KeyEnter},
	"esc":    {Code: tea.KeyEscape},
	"tab":    {Code: tea.KeyTab},
	"ctrl+c": {Code: 'c', Mod: tea.ModCtrl},
}

func keyMsg(k string) tea.KeyPressMsg {
	if msg, ok := specialKeys[k]; ok {
		return msg
	}
	return tea.KeyPressMsg{Code: []rune(k)[0], Text: k}
}

func press(m Model, keys ...string) Model {
	for _, k := range keys {
		next, _ := m.Update(keyMsg(k))
		m = next.(Model)
	}
	return m
}

func TestKeyMsg(t *testing.T) {
	for _, k := range []string{"j", "G", "q", "up", "down", "left", "right", "enter", "esc", "tab", "ctrl+c"} {
		if got := keyMsg(k).String(); got != k {
			t.Errorf("keyMsg(%q).String() = %q", k, got)
		}
	}
}

func TestHandleKey(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		want state
	}{
		{
			name: "starts on the sidebar at about",
			keys: nil,
			want: state{Focus: focusSidebar, Section: sectionAbout},
		},
		{
			name: "k on the first section stays there",
			keys: []string{"k", "up"},
			want: state{Focus: focusSidebar, Section: sectionAbout},
		},
		{
			name: "j past the last section stays on contact",
			keys: []string{"j", "j", "j", "j", "j", "j", "down"},
			want: state{Focus: focusSidebar, Section: sectionContact},
		},
		{
			name: "enter, l and right go into the panel",
			keys: []string{"l"},
			want: state{Focus: focusPanel, Section: sectionAbout},
		},
		{
			name: "esc, h and left on the sidebar do nothing",
			keys: []string{"esc", "h", "left"},
			want: state{Focus: focusSidebar, Section: sectionAbout},
		},
		{
			name: "tab toggles focus",
			keys: []string{"tab"},
			want: state{Focus: focusPanel, Section: sectionAbout},
		},
		{
			name: "project list stops at the last project",
			keys: []string{"j", "j", "l", "j", "j", "j", "j"},
			want: state{Focus: focusPanel, Section: sectionProjects, Project: 2},
		},
		{
			name: "project list stops at the first project",
			keys: []string{"j", "j", "l", "k", "k"},
			want: state{Focus: focusPanel, Section: sectionProjects},
		},
		{
			name: "enter opens the selected project",
			keys: []string{"j", "j", "l", "j", "enter"},
			want: state{Focus: focusPanel, Section: sectionProjects, InDetail: true, Project: 1},
		},
		{
			name: "right also opens the project",
			keys: []string{"j", "j", "l", "right"},
			want: state{Focus: focusPanel, Section: sectionProjects, InDetail: true},
		},
		{
			name: "tab, tab from a detail returns to the detail",
			keys: []string{"j", "j", "l", "enter", "j", "tab", "tab"},
			want: state{Focus: focusPanel, Section: sectionProjects, InDetail: true, Scroll: 1},
		},
		{
			name: "esc in a detail goes back to the list",
			keys: []string{"j", "j", "l", "enter", "j", "esc"},
			want: state{Focus: focusPanel, Section: sectionProjects},
		},
		{
			name: "esc in the list goes back to the sidebar",
			keys: []string{"j", "j", "l", "esc"},
			want: state{Focus: focusSidebar, Section: sectionProjects},
		},
		{
			name: "changing section closes the detail and keeps the project",
			keys: []string{"j", "j", "l", "j", "enter", "j", "tab", "j", "k"},
			want: state{Focus: focusSidebar, Section: sectionProjects, Project: 1},
		},
		{
			name: "changing section resets scroll",
			keys: []string{"l", "j", "j", "tab", "j"},
			want: state{Focus: focusSidebar, Section: sectionExperience},
		},
		{
			name: "scroll never goes below zero",
			keys: []string{"l", "j", "k", "k", "up"},
			want: state{Focus: focusPanel, Section: sectionAbout},
		},
		{
			name: "g jumps to the top",
			keys: []string{"l", "j", "j", "j", "g"},
			want: state{Focus: focusPanel, Section: sectionAbout},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := stateOf(press(newTestModel(3), tc.keys...))
			if got != tc.want {
				t.Errorf("after %q\n got: %+v\nwant: %+v", tc.keys, got, tc.want)
			}
		})
	}
}

func TestHandleKeyNoProjects(t *testing.T) {
	got := stateOf(press(newTestModel(0), "j", "j", "l", "j", "enter"))
	want := state{Focus: focusPanel, Section: sectionProjects}
	if got != want {
		t.Errorf("got: %+v\nwant: %+v", got, want)
	}
}

func TestQuitKeys(t *testing.T) {
	for _, key := range []string{"q", "ctrl+c"} {
		t.Run(key, func(t *testing.T) {
			_, cmd := newTestModel(1).Update(keyMsg(key))
			if cmd == nil {
				t.Fatal("want a quit command, got nil")
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Errorf("want tea.QuitMsg, got %T", cmd())
			}
		})
	}
}

func TestUpdateWindowSize(t *testing.T) {
	next, _ := newTestModel(1).Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	m, ok := next.(Model)
	if !ok {
		t.Fatalf("Update returned %T, want tui.Model", next)
	}
	if m.width != 120 || m.height != 40 {
		t.Errorf("size = %dx%d, want 120x40", m.width, m.height)
	}
}
