package tui

import (
	"strings"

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

	switch m.layout {
	case layoutTooSmall:
		content = m.tooSmallView()
	case layoutCompact:
		content = m.compactView()
	}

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

	contentWidth, _ := m.contentSize()
	content := lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(contentWidth).Render(m.visibleContent()),
		m.scrollbarView(),
	)
	return style.Width(width).Height(height).Padding(1, 1, 1, 2).Render(content)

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

func (m Model) sectionContent(width int) string {
	switch m.section {
	case sectionAbout:
		return m.aboutView(width)
	case sectionExperience:
		return m.experienceView(width)
	case sectionProjects:
		if m.inDetail {
			return m.projectDetailView(width)
		}
		return m.projectListView(width)
	case sectionContact:
		return m.contactView(width)
	case sectionSkills:
		return m.skillsView(width)
	default:
		return dimStyle.Render("nothing here yet")
	}
}

// Espacio dentro de la caja, sin borde ni padding.
func (m Model) contentSize() (width, height int) {
	if m.layout == layoutCompact {
		return m.width - 6, m.height - 7
	}

	return min(m.width, maxWidth) - sidebarWidth - 6, max(m.height-6, 0)
}

func (m Model) contentLines() []string {
	width, _ := m.contentSize()
	content := strings.TrimRight(m.sectionContent(width), "\n")
	return strings.Split(content, "\n")
}

func (m Model) visibleContent() string {
	_, height := m.contentSize()
	lines := m.contentLines()
	start := min(m.scroll, len(lines))
	end := min(start+height, len(lines))
	return strings.Join(lines[start:end], "\n")
}

func (m Model) maxScroll() int {
	_, height := m.contentSize()
	return max(len(m.contentLines())-height, 0)
}

func (m Model) scrollbarView() string {
	_, height := m.contentSize()
	last := m.maxScroll()
	if last == 0 || height == 0 {
		return ""
	}
	row := m.scroll * (height - 1) / last

	return strings.Repeat("\n", row) + dimStyle.Render("▐")
}

func (m Model) tooSmallView() string {
	msg := dimStyle.Width(m.width).Align(lipgloss.Center).
		Render("terminal too small — resize to continue")
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, msg)
}

func (m Model) tabsView() string {
	left, right := "", ""
	if m.section > sectionAbout {
		left = "‹ " + (m.section - 1).String() + " · "
	}
	if m.section < sectionContact {
		right = " · " + (m.section + 1).String() + " ›"
	}

	current := strings.ToUpper(m.section.String())
	return dimStyle.Render(left) + titleStyle.Render(current) + dimStyle.Render(right)
}

func (m Model) compactView() string {
	return m.headerView() + "\n" +
		m.tabsView() + "\n" +
		m.panelView(m.width, m.height-3) + "\n" +
		m.helpView()
}
