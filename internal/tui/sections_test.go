package tui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/H5RV948/Resume_TUI/internal/resume"
)

func TestLabelRow(t *testing.T) {
	if got := labelRow("phone", "", 40); got != "" {
		t.Errorf("empty value should render nothing, got %q", got)
	}

	got := ansi.Strip(labelRow("tools", "Nmap, Metasploit, cURL, Docker", 30))
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	if len(lines) < 2 {
		t.Fatalf("want a wrapped row, got %q", got)
	}
	for i, line := range lines {
		if w := lipgloss.Width(line); w > 30 {
			t.Errorf("line %d is %d wide, want at most 30", i, w)
		}
		if i > 0 && !strings.HasPrefix(line, strings.Repeat(" ", labelWidth)) {
			t.Errorf("line %d is not aligned with the value: %q", i, line)
		}
	}
}

func TestSectionContent(t *testing.T) {
	r := &resume.Resume{
		Personal: resume.Personal{Email: "ada@example.com"},
		Skills:   resume.Skills{Tools: []string{"Nmap", "cURL"}},
	}
	tests := []struct {
		section Section
		want    []string
	}{
		{sectionContact, []string{"Contact", "ada@example.com"}},
		{sectionSkills, []string{"Skills", "Nmap, cURL"}},
	}

	for _, tc := range tests {
		t.Run(tc.section.String(), func(t *testing.T) {
			got := ansi.Strip(New(r).setSection(tc.section).sectionContent(60))
			for _, want := range tc.want {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q in:\n%s", want, got)
				}
			}
		})
	}
}

func TestEntryTitle(t *testing.T) {
	got := strings.TrimSuffix(ansi.Strip(entryTitle("Tecnológico", "June 2029", 40)), "\n")
	if !strings.HasPrefix(got, "Tecnológico") || !strings.HasSuffix(got, "June 2029") {
		t.Errorf("want title on the left and date on the right, got %q", got)
	}
	if w := lipgloss.Width(got); w != 40 {
		t.Errorf("width = %d, want 40", w)
	}
}

func TestAboutView(t *testing.T) {
	full := &resume.Resume{
		Personal: resume.Personal{Profile: "Builds engines."},
		Education: &resume.Education{
			Institution: "Tec", Degree: "B.S.", GPA: "95/100", Distinctions: []string{"Scholarship"},
		},
		Certifications: []resume.Certification{{Name: "CPTS", Issuer: "HTB", Bullets: []string{"Footprinting"}}},
	}
	got := ansi.Strip(New(full).aboutView(60))
	for _, want := range []string{"Builds engines.", "B.S. · GPA 95/100", "• Scholarship", "CPTS", "HTB", "• Footprinting"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}

	empty := ansi.Strip(New(&resume.Resume{}).aboutView(60))
	for _, unwanted := range []string{"Education", "Certifications", "GPA"} {
		if strings.Contains(empty, unwanted) {
			t.Errorf("empty resume should not show %q:\n%s", unwanted, empty)
		}
	}
}

func TestExperienceView(t *testing.T) {
	full := &resume.Resume{
		Experience:   []resume.Experience{{Organization: "NIC", Role: "Intern", Period: "2026", Bullets: []string{"Automated reports"}}},
		Competitions: []resume.Competition{{Name: "CTF", TeamName: "Borregitos", Date: "2025"}},
		Activities:   []resume.Activity{{Name: "Club", Tag: "Mentor", Date: "2024"}},
	}
	got := ansi.Strip(New(full).experienceView(60))
	for _, want := range []string{"NIC", "Intern", "• Automated reports", "Competitions", "Borregitos", "Activities", "Mentor"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}

	empty := ansi.Strip(New(&resume.Resume{}).experienceView(60))
	if !strings.Contains(empty, "nothing here yet") {
		t.Errorf("empty section should say so:\n%s", empty)
	}
	for _, unwanted := range []string{"Competitions", "Activities"} {
		if strings.Contains(empty, unwanted) {
			t.Errorf("empty resume should not show %q:\n%s", unwanted, empty)
		}
	}
}

func TestProjectListView(t *testing.T) {
	m := New(&resume.Resume{Projects: []resume.Project{
		{Name: "Scanner", Description: strings.Repeat("long ", 30)},
		{Name: "Homelab"},
	}}).setSection(sectionProjects)
	m = press(m, "l", "j")

	got := ansi.Strip(m.projectListView(50))
	if !strings.Contains(got, "▌ Homelab") || strings.Count(got, "▌") != 1 {
		t.Errorf("want only Homelab selected:\n%s", got)
	}
	rows := strings.Split(strings.TrimSpace(got), "\n")[2:]
	if len(rows) != 2 {
		t.Fatalf("want one line per project, got %d:\n%s", len(rows), got)
	}
	if w := lipgloss.Width(got); w != 50 {
		t.Errorf("width = %d, want 50", w)
	}

	empty := ansi.Strip(New(&resume.Resume{}).projectListView(50))
	if !strings.Contains(empty, "nothing here yet") {
		t.Errorf("empty list should say so:\n%s", empty)
	}
}

func TestProjectDetailView(t *testing.T) {
	m := New(&resume.Resume{Projects: []resume.Project{
		{Name: "Homelab"},
		{Name: "Scanner", Tags: []string{"Go", "Docker"}, Date: "2026", Bullets: []string{"Scans things"}},
	}}).setSection(sectionProjects)
	m = press(m, "l", "j", "enter")

	got := ansi.Strip(m.sectionContent(60))
	for _, want := range []string{"projects › Scanner", "Go · Docker", "2026", "• Scans things"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "repo") {
		t.Errorf("repo row should be hidden when empty:\n%s", got)
	}
}
