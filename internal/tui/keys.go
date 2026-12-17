package tui

import tea "charm.land/bubbletea/v2"

func (m Model) handleKey(key string) (Model, tea.Cmd) {
	// Global keys
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "tab":
		if m.focus == focusSidebar {
			m.focus = focusPanel
		} else {
			m.focus = focusSidebar
		}
		return m, nil
	}

	switch m.focus {
	case focusSidebar:
		return m.sidebarKey(key), nil
	case focusPanel:
		if m.section == sectionProjects && !m.inDetail {
			return m.projectListKey(key), nil
		}
		return m.panelKey(key), nil
	}
	return m, nil
}

// Focus on the sidebar
func (m Model) sidebarKey(key string) Model {
	switch key {
	case "j", "down":
		m = m.setSection(min(m.section+1, sectionContact))
	case "k", "up":
		m = m.setSection(max(m.section-1, sectionAbout))
	case "enter", "l", "right":
		m.focus = focusPanel
	}
	return m
}

// Focus on the panel, projects section, list level.
func (m Model) projectListKey(key string) Model {
	last := len(m.resume.Projects) - 1

	switch key {
	case "j", "down":
		m.selectedProject = max(min(m.selectedProject+1, last), 0)
	case "k", "up":
		m.selectedProject = max(m.selectedProject-1, 0)
	case "enter", "l", "right":
		if last >= 0 { // never open a detail for a project that doesn't exist
			m.inDetail = true
			m.scroll = 0
		}
	case "esc", "h", "left":
		m.focus = focusSidebar
	}
	return m
}

// Focus on the panel, any scrollable view (other sections or a project detail).
func (m Model) panelKey(key string) Model {
	switch key {
	case "j", "down":
		m.scroll++
	case "k", "up":
		m.scroll = max(m.scroll-1, 0)
	case "g":
		m.scroll = 0
	case "G":
		// TODO(step 4): jump to bottom once content height is known.
	case "esc", "h", "left":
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
