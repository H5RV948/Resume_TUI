package resume

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// minimalTOML is the smallest resume that passes Validate.
const minimalTOML = `
[personal]
name = "Jane Doe"
email = "jane@example.com"
github = "https://github.com/jane"
linkedin = "https://linkedin.com/in/jane"

[skills]
tools = ["Nmap"]
systems = ["Linux"]
languages = ["Go"]
spoken = ["English"]

[[projects]]
name = "Scanner"
date = "2026"
tags = ["Go"]
bullets = ["Built it"]
`

// writeTOML writes content to a temporary file and returns its path.
// t.TempDir is deleted automatically when the test ends.
func writeTOML(t *testing.T, content string) string {
	t.Helper() // failures are reported at the caller's line, not here
	path := filepath.Join(t.TempDir(), "resume.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("writing temp file: %v", err)
	}
	return path
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		content string
		// check inspects the error; nil means Load must succeed.
		check func(t *testing.T, err error)
	}{
		{
			name:    "valid minimal resume",
			content: minimalTOML,
		},
		{
			name:    "unknown key is rejected",
			content: minimalTOML + "\n[[competitions]]\nname = \"CTF\"\nteam_name = \"T\"\ndate = \"2026\"\ntag = \"oops\"\nbullets = [\"x\"]\n",
			check: func(t *testing.T, err error) {
				// errors.As works because Load wraps with %w.
				var strict *toml.StrictMissingError
				if !errors.As(err, &strict) {
					t.Fatalf("want *toml.StrictMissingError, got %T: %v", err, err)
				}
			},
		},
		{
			name:    "wrong type is rejected",
			content: strings.Replace(minimalTOML, `tags = ["Go"]`, `tags = "Go"`, 1),
			check: func(t *testing.T, err error) {
				if err == nil {
					t.Fatal("want error for string in []string field, got nil")
				}
			},
		},
		{
			name:    "invalid TOML syntax",
			content: "[personal\nname = ",
			check: func(t *testing.T, err error) {
				if err == nil {
					t.Fatal("want syntax error, got nil")
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, err := Load(writeTOML(t, tc.content))

			if tc.check != nil {
				tc.check(t, err)
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if r.Personal.Name != "Jane Doe" {
				t.Errorf("Personal.Name = %q, want %q", r.Personal.Name, "Jane Doe")
			}
			if r.Education != nil {
				t.Errorf("Education = %+v, want nil when [education] is absent", r.Education)
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "does-not-exist.toml"))
	// The original os error survives the wrapping, so callers can tell
	// "file missing" apart from "file is broken".
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("want os.ErrNotExist, got %v", err)
	}
}

// validResume returns a fresh valid Resume. Each test case gets its own copy,
// so mutating it can't leak into other cases.
func validResume() *Resume {
	return &Resume{
		Personal: Personal{
			Name:     "Jane Doe",
			Email:    "jane@example.com",
			GitHub:   "https://github.com/jane",
			LinkedIn: "https://linkedin.com/in/jane",
		},
		Skills: Skills{
			Tools:     []string{"Nmap"},
			Systems:   []string{"Linux"},
			Languages: []string{"Go"},
			Spoken:    []string{"English"},
		},
		Projects: []Project{{
			Name:    "Scanner",
			Date:    "2026",
			Tags:    []string{"Go"},
			Bullets: []string{"Built it"},
		}},
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(r *Resume)
		wantErr []string // substrings that must appear; empty means no error
	}{
		{
			name:   "valid resume",
			mutate: func(r *Resume) {},
		},
		{
			name:    "missing name",
			mutate:  func(r *Resume) { r.Personal.Name = "" },
			wantErr: []string{"personal.name is required"},
		},
		{
			name:    "whitespace-only name counts as empty",
			mutate:  func(r *Resume) { r.Personal.Name = "   " },
			wantErr: []string{"personal.name is required"},
		},
		{
			name:    "no projects",
			mutate:  func(r *Resume) { r.Projects = nil },
			wantErr: []string{"at least one project is required"},
		},
		{
			name: "complete education is fine",
			mutate: func(r *Resume) {
				r.Education = &Education{Institution: "Tec", Degree: "CS", Distinctions: []string{"x"}}
			},
		},
		{
			name:    "incomplete education",
			mutate:  func(r *Resume) { r.Education = &Education{Institution: "Tec"} },
			wantErr: []string{"education.degree is required", "education.distinctions must have at least one item"},
		},
		{
			name: "error names the failing entry",
			mutate: func(r *Resume) {
				r.Certifications = []Certification{
					{Name: "Sec+", Date: "2026", Issuer: "CompTIA"},
					{Name: "Broken"},
				}
			},
			wantErr: []string{"certifications[1].date is required", "certifications[1].issuer is required"},
		},
		{
			name: "reports every error at once",
			mutate: func(r *Resume) {
				r.Personal.Email = ""
				r.Skills.Tools = nil
			},
			wantErr: []string{"personal.email is required", "skills.tools must have at least one item"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := validResume()
			tc.mutate(r)
			err := r.Validate()

			if len(tc.wantErr) == 0 {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("want errors %q, got nil", tc.wantErr)
			}
			for _, want := range tc.wantErr {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err, want)
				}
			}
		})
	}
}

// TestRepoResume guards the real resume.toml shipped with the project,
// so a typo there fails `go test` instead of crashing the app.
func TestRepoResume(t *testing.T) {
	r, err := Load("../../resume.toml")
	if err != nil {
		var strict *toml.StrictMissingError
		if errors.As(err, &strict) {
			t.Fatalf("unknown keys in resume.toml:\n%s", strict.String())
		}
		t.Fatalf("loading resume.toml: %v", err)
	}
	if err := r.Validate(); err != nil {
		t.Fatalf("resume.toml is invalid:\n%v", err)
	}
}

// TestLoadOptionalDesignFields checks the fields added for DESIGN.md:
// they load when present and are not required by Validate.
func TestLoadOptionalDesignFields(t *testing.T) {
	content := strings.Replace(minimalTOML, `name = "Jane Doe"`, `name = "Jane Doe"
tagline = "appsec / security eng"`, 1)
	content = strings.Replace(content, `name = "Scanner"`, `name = "Scanner"
repo = "github.com/jane/scanner"`, 1)

	r, err := Load(writeTOML(t, content))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := r.Personal.Tagline, "appsec / security eng"; got != want {
		t.Errorf("Personal.Tagline = %q, want %q", got, want)
	}
	if got, want := r.Projects[0].Repo, "github.com/jane/scanner"; got != want {
		t.Errorf("Projects[0].Repo = %q, want %q", got, want)
	}

	// minimalTOML has neither field, and it must still validate.
	r, err = Load(writeTOML(t, minimalTOML))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := r.Validate(); err != nil {
		t.Errorf("tagline and repo must be optional, got: %v", err)
	}
}

func TestCertificationBulletsAreOptional(t *testing.T) {
	content := minimalTOML + `
[[certifications]]
name = "With bullets"
date = "2026"
issuer = "Acme"
bullets = ["one", "two"]

[[certifications]]
name = "Without bullets"
date = "2026"
issuer = "Acme"
`
	r, err := Load(writeTOML(t, content))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := r.Validate(); err != nil {
		t.Fatalf("bullets should be optional: %v", err)
	}

	certs := r.Certifications[len(r.Certifications)-2:]
	if got := len(certs[0].Bullets); got != 2 {
		t.Errorf("got %d bullets, want 2", got)
	}
	if got := len(certs[1].Bullets); got != 0 {
		t.Errorf("got %d bullets, want 0", got)
	}
}
