package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/H5RV948/Resume_TUI/internal/resume"
)

var _ tea.Model = Model{}

type Focus int
type Section int
type Layout int

const (
	focusSidebar Focus = iota
	focusPanel
)

func (f Focus) String() string {
	switch f {
	case focusSidebar:
		return "sidebar"
	case focusPanel:
		return "panel"
	default:
		return "unknown"
	}
}

const (
	sectionAbout Section = iota
	sectionExperience
	sectionProjects
	sectionSkills
	sectionContact
)

func (s Section) String() string {
	switch s {
	case sectionAbout:
		return "about"
	case sectionExperience:
		return "experience"
	case sectionProjects:
		return "projects"
	case sectionSkills:
		return "skills"
	case sectionContact:
		return "contact"
	default:
		return "unknown"
	}
}

const (
	layoutFull Layout = iota
	layoutCompact
	layoutTooSmall
)

type Model struct {
	focus   Focus
	section Section
	layout  Layout
	resume  *resume.Resume

	inDetail        bool
	scroll          int
	width           int
	height          int
	selectedProject int
}

func New(r *resume.Resume) Model {
	// "make the zero value useful"
	return Model{resume: r}
}

// using the interface/contract of bubbletea
func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layout = layoutFor(m.width, m.height)
		if m.layout == layoutCompact {
			m.focus = focusPanel
		}
		m.scroll = min(m.scroll, m.maxScroll())
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func layoutFor(width, height int) Layout {
	if width < 40 || height < 15 {
		return layoutTooSmall
	}

	if width < 70 {
		return layoutCompact
	}

	return layoutFull
}
