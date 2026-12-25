package tui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

type keyMap struct {
	Up      key.Binding
	Down    key.Binding
	Top     key.Binding
	Bottom  key.Binding
	Tab     key.Binding
	Open    key.Binding
	Back    key.Binding
	Quit    key.Binding
	Move    key.Binding
	Scroll  key.Binding
	Section key.Binding
	Prev    key.Binding
	Next    key.Binding
}

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("k", "up"),
		key.WithHelp("k/↑", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("j", "down"),
		key.WithHelp("j/↓", "down"),
	),
	Top: key.NewBinding(
		key.WithKeys("g"),
		key.WithHelp("g", "top"),
	),
	Bottom: key.NewBinding(
		key.WithKeys("G"),
		key.WithHelp("G", "bottom"),
	),
	Tab: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "switch pane"),
	),
	Open: key.NewBinding(
		key.WithKeys("enter", "l", "right"),
		key.WithHelp("enter", "open"),
	),
	Back: key.NewBinding(
		key.WithKeys("esc", "h", "left"),
		key.WithHelp("esc", "back"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	Move: key.NewBinding(
		key.WithKeys("j", "k"),
		key.WithHelp("j/k", "move"),
	),
	Scroll: key.NewBinding(
		key.WithKeys("j", "k"),
		key.WithHelp("j/k", "scroll"),
	),
	Section: key.NewBinding(
		key.WithKeys("h", "l"),
		key.WithHelp("h/l", "section"),
	),
	Prev: key.NewBinding(key.WithKeys("h", "left")),
	Next: key.NewBinding(key.WithKeys("l", "right")),
}

func (m Model) handleKey(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	// Global keys
	switch {
	case key.Matches(msg, keys.Quit):
		return m, tea.Quit
	case m.layout == layoutCompact:
		return m.compactKey(msg), nil
	case key.Matches(msg, keys.Tab):
		if m.focus == focusSidebar {
			m.focus = focusPanel
		} else {
			m.focus = focusSidebar
		}
		return m, nil
	}

	switch m.focus {
	case focusSidebar:
		return m.sidebarKey(msg), nil
	case focusPanel:
		if m.section == sectionProjects && !m.inDetail {
			return m.projectListKey(msg), nil
		}
		return m.panelKey(msg), nil
	}
	return m, nil
}

// Focus on the sidebar
func (m Model) sidebarKey(msg tea.KeyPressMsg) Model {
	switch {
	case key.Matches(msg, keys.Down):
		m = m.setSection(min(m.section+1, sectionContact))
	case key.Matches(msg, keys.Up):
		m = m.setSection(max(m.section-1, sectionAbout))
	case key.Matches(msg, keys.Open):
		m.focus = focusPanel
	}
	return m
}

// Focus on the panel, projects section, list level.
func (m Model) projectListKey(msg tea.KeyPressMsg) Model {
	last := len(m.resume.Projects) - 1

	switch {
	case key.Matches(msg, keys.Down):
		m.selectedProject = max(min(m.selectedProject+1, last), 0)
	case key.Matches(msg, keys.Up):
		m.selectedProject = max(m.selectedProject-1, 0)
	case key.Matches(msg, keys.Open):
		if last >= 0 { // never open a detail for a project that doesn't exist
			m.inDetail = true
			m.scroll = 0
		}
	case key.Matches(msg, keys.Back):
		m.focus = focusSidebar
	}
	return m
}

// Focus on the panel, any scrollable view (other sections or a project detail).
func (m Model) panelKey(msg tea.KeyPressMsg) Model {
	switch {
	case key.Matches(msg, keys.Down):
		m.scroll = min(m.scroll+1, m.maxScroll())
	case key.Matches(msg, keys.Up):
		m.scroll = max(m.scroll-1, 0)
	case key.Matches(msg, keys.Top):
		m.scroll = 0
	case key.Matches(msg, keys.Bottom):
		m.scroll = m.maxScroll()
	case key.Matches(msg, keys.Back):
		if m.inDetail {
			m.inDetail = false // detail → list, focus stays on the panel
			m.scroll = 0
		} else {
			m.focus = focusSidebar
		}
	}
	return m
}

// selectedProject is kept on purpose
func (m Model) setSection(s Section) Model {
	if s != m.section {
		m.section = s
		m.scroll = 0
		m.inDetail = false
	}
	return m
}

func (m Model) helpKeys() []key.Binding {
	if m.layout == layoutCompact {
		if m.inDetail {
			return []key.Binding{keys.Section, keys.Scroll, keys.Back, keys.Quit}
		}
		if m.section == sectionProjects {
			return []key.Binding{keys.Section, keys.Move, keys.Open, keys.Quit}
		}
		return []key.Binding{keys.Section, keys.Scroll, keys.Quit}
	}

	if m.focus == focusSidebar {
		return []key.Binding{keys.Move, keys.Open, keys.Tab, keys.Quit}
	}
	if m.section == sectionProjects && !m.inDetail {
		return []key.Binding{keys.Move, keys.Open, keys.Back, keys.Tab, keys.Quit}
	}
	return []key.Binding{keys.Scroll, keys.Top, keys.Bottom, keys.Back, keys.Tab, keys.Quit}

}

func (m Model) compactKey(msg tea.KeyPressMsg) Model {
	switch {
	case key.Matches(msg, keys.Prev):
		return m.setSection(max(m.section-1, sectionAbout))

	case key.Matches(msg, keys.Next):
		return m.setSection(min(m.section+1, sectionContact))

	case key.Matches(msg, keys.Back) && !m.inDetail:
		return m
	case m.section == sectionProjects && !m.inDetail:
		return m.projectListKey(msg)
	default:
		return m.panelKey(msg)
	}
}
