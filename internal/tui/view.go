package tui

import (
	"charm.land/bubbles/v2/help"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const sidebarWidth = 18
const maxWidth = 100

func (m Model) View() tea.View {
	width := min(m.width, maxWidth)
	paneHeight := m.height - 2 // header + help bar
	panes := lipgloss.JoinHorizontal(lipgloss.Top,
		m.sidebarView(paneHeight),
		m.panelView(width-sidebarWidth, paneHeight),
	)
	content := m.headerView() + "\n" + panes + "\n" + m.helpView()
	content = lipgloss.PlaceHorizontal(m.width, lipgloss.Center, content)

	v := tea.NewView(content)
	v.AltScreen = true

	return v
}

func (m Model) headerView() string {
	header := titleStyle.Render(m.resume.Personal.Name)

	if m.resume.Personal.Tagline != "" {
		header += dimStyle.Render(" · " + m.resume.Personal.Tagline)
	}

	return header
}

func (m Model) sidebarView(height int) string {
	style := paneStyle
	if m.focus == focusSidebar {
		style = style.BorderForeground(borderFocus)
	}
	content := ""
	for s := sectionAbout; s <= sectionContact; s++ {
		selected := s == m.section
		focused := m.focus == focusSidebar
		content += "\n" + itemView(s.String(), selected, focused, sidebarWidth-2)
	}

	return style.Width(sidebarWidth).Height(height).Render(content)
}

func (m Model) panelView(width, height int) string {
	style := paneStyle
	if m.focus == focusPanel {
		style = style.BorderForeground(borderFocus)
	}

	return style.Width(width).Height(height).Render("texto de relleno")
}

func itemView(label string, selected, focused bool, width int) string {
	if !selected {
		return dimStyle.Render("  " + label)
	}

	marker := lipgloss.NewStyle().
		Foreground(accent).
		Background(selection).
		Render("▌")

	style := lipgloss.NewStyle().
		Foreground(text).
		Background(selection).
		Bold(focused).
		Width(width - 1)

	return marker + style.Render(" "+label)
}

func (m Model) helpView() string {
	h := help.New()
	h.ShortSeparator = "   "
	h.Styles.ShortKey = mutedStyle
	h.Styles.ShortDesc = dimStyle
	h.Styles.Ellipsis = dimStyle
	h.SetWidth(min(m.width, maxWidth))

	return h.ShortHelpView(m.helpKeys())
}
