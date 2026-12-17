package tui

import (
	"fmt"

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

func (m Model) View() tea.View {
	text := fmt.Sprintf("focus: %v | section: %v | detail: %v | project: %v | scroll: %v %vx%v", m.focus, m.section, m.inDetail, m.selectedProject, m.scroll, m.width, m.height)

	v := tea.NewView(text)
	v.AltScreen = true

	return v
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyPressMsg:
		return m.handleKey(msg.String())
	}
	return m, nil
}
