package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/H5RV948/Resume_TUI/internal/resume"
)

const labelWidth = 11

func labelRow(label, value string, width int) string {
	if value == "" {
		return ""
	}
	return lipgloss.JoinHorizontal(lipgloss.Top,
		dimStyle.Width(labelWidth).Render(label),
		textStyle.Width(width-labelWidth).Render(value),
	) + "\n"
}

func (m Model) contactView(width int) string {
	p := m.resume.Personal
	content := titleStyle.Render("Contact") + "\n\n"

	content += labelRow("email", p.Email, width)
	content += labelRow("phone", p.PhoneNumber, width)
	content += labelRow("location", p.Location, width)
	content += labelRow("github", p.GitHub, width)
	content += labelRow("linkedin", p.LinkedIn, width)

	return content
}

func (m Model) skillsView(width int) string {
	s := m.resume.Skills
	content := titleStyle.Render("Skills") + "\n\n"

	content += labelRow("systems", strings.Join(s.Systems, ", "), width)
	content += labelRow("networking", strings.Join(s.Networking, ", "), width)
	content += labelRow("security", strings.Join(s.Security, ", "), width)
	content += labelRow("languages", strings.Join(s.Languages, ", "), width)
	content += labelRow("tools", strings.Join(s.Tools, ", "), width)
	content += labelRow("spoken", strings.Join(s.Spoken, ", "), width)

	return content
}

func entryTitle(title, date string, width int) string {
	right := dimStyle.Render(" " + date)
	left := textStyle.Bold(true).Width(width - lipgloss.Width(right)).Render(title)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, right) + "\n"
}

func bullet(s string, width int) string {
	return lipgloss.JoinHorizontal(lipgloss.Top,
		dimStyle.Render("• "),
		textStyle.Width(width-2).Render(s),
	) + "\n"
}

func entry(title, date, subtitle string, bullets []string, width int) string {
	content := entryTitle(title, date, width)
	content += mutedStyle.Width(width).Render(subtitle) + "\n"
	for _, b := range bullets {
		content += bullet(b, width)
	}
	return content + "\n"
}

func (m Model) aboutView(width int) string {
	r := m.resume
	content := titleStyle.Render("About") + "\n\n"

	if r.Personal.Profile != "" {
		content += textStyle.Width(width).Render(r.Personal.Profile) + "\n\n"
	}

	if e := r.Education; e != nil {
		degree := e.Degree
		if e.GPA != "" {
			degree += " · GPA " + e.GPA
		}

		content += titleStyle.Render("Education") + "\n\n"
		content += entry(e.Institution, e.ExpectedGraduation, degree, e.Distinctions, width)
	}

	if len(r.Certifications) > 0 {
		content += titleStyle.Render("Certifications") + "\n\n"
		for _, c := range r.Certifications {
			content += entry(c.Name, c.Date, c.Issuer, c.Bullets, width)
		}
	}

	return content
}

func (m Model) experienceView(width int) string {
	r := m.resume
	content := titleStyle.Render("Experience") + "\n\n"

	if len(r.Experience) == 0 {
		content += dimStyle.Render("nothing here yet") + "\n\n"
	}
	for _, x := range r.Experience {
		content += entry(x.Organization, x.Period, x.Role, x.Bullets, width)
	}

	if len(r.Competitions) > 0 {
		content += titleStyle.Render("Competitions") + "\n\n"
		for _, c := range r.Competitions {
			content += entry(c.Name, c.Date, c.TeamName, c.Bullets, width)
		}
	}

	if len(r.Activities) > 0 {
		content += titleStyle.Render("Activities") + "\n\n"
		for _, a := range r.Activities {
			content += entry(a.Name, a.Date, a.Tag, a.Bullets, width)
		}
	}

	return content
}

func (m Model) projectListView(width int) string {
	projects := m.resume.Projects
	content := titleStyle.Render("Projects") + "\n\n"

	if len(projects) == 0 {
		return content + dimStyle.Render("nothing here yet")
	}

	nameWidth := 0
	for _, p := range projects {
		nameWidth = max(nameWidth, lipgloss.Width(p.Name))
	}
	nameWidth = min(nameWidth, width/2)

	for i, p := range projects {
		content += projectRow(p, nameWidth, i == m.selectedProject, m.focus == focusPanel, width) + "\n"
	}
	return content
}

func projectRow(p resume.Project, nameWidth int, selected, focused bool, width int) string {
	base := lipgloss.NewStyle()
	marker := " "
	if selected {
		base = base.Background(selection)
		marker = "▌"
	}

	const gap = 3
	descWidth := width - nameWidth - gap - 2 // marker + space
	name := ansi.Truncate(p.Name, nameWidth, "…")
	desc := ansi.Truncate(p.Description, descWidth, "…")

	return base.Foreground(accent).Render(marker) +
		base.Foreground(text).Bold(selected && focused).Width(nameWidth+gap+1).Render(" "+name) +
		base.Foreground(muted).Width(descWidth).Render(desc)
}

func (m Model) projectDetailView(width int) string {
	p := m.resume.Projects[m.selectedProject]
	content := dimStyle.Render("projects › ") + titleStyle.Render(p.Name) + "\n\n"

	if p.Description != "" {
		content += textStyle.Width(width).Render(p.Description) + "\n\n"
	}

	content += labelRow("stack", strings.Join(p.Tags, " · "), width)
	content += labelRow("date", p.Date, width)
	content += labelRow("repo", p.Repo, width)
	content += "\n"

	for _, b := range p.Bullets {
		content += bullet(b, width)
	}
	return content
}
