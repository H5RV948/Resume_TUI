package resume

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type Resume struct {
	Personal       Personal        `toml:"personal"`
	Education      *Education      `toml:"education"` // nil si no hay [education]
	Skills         Skills          `toml:"skills"`
	Experience     []Experience    `toml:"experience"`
	Projects       []Project       `toml:"projects"`
	Certifications []Certification `toml:"certifications"`
	Competitions   []Competition   `toml:"competitions"`
	Activities     []Activity      `toml:"activities"`
}

type Personal struct {
	Name        string `toml:"name"`
	Tagline     string `toml:"tagline"` // optional: header shows only the name if empty
	Email       string `toml:"email"`
	Profile     string `toml:"profile"`
	PhoneNumber string `toml:"phone_number"`
	Location    string `toml:"location"`
	GitHub      string `toml:"github"`
	LinkedIn    string `toml:"linkedin"`
}

type Education struct {
	Institution        string   `toml:"institution"`
	Degree             string   `toml:"degree"`
	GPA                string   `toml:"gpa"`
	ExpectedGraduation string   `toml:"expected_graduation"`
	Distinctions       []string `toml:"distinctions"`
	RelevantCourses    []string `toml:"relevant_courses"`
}

type Skills struct {
	Tools      []string `toml:"tools"`
	Systems    []string `toml:"systems"`
	Languages  []string `toml:"languages"`
	Spoken     []string `toml:"spoken"`
	Networking []string `toml:"networking"`
	Security   []string `toml:"security"`
}

type Experience struct {
	Role         string   `toml:"role"`
	Organization string   `toml:"organization"`
	Period       string   `toml:"period"`
	Bullets      []string `toml:"bullets"`
}

type Project struct {
	Name        string   `toml:"name"`
	Description string   `toml:"description"`
	Repo        string   `toml:"repo"` // optional: detail view omits the row if empty
	Tags        []string `toml:"tags"`
	Bullets     []string `toml:"bullets"`
	Date        string   `toml:"date"`
}

type Certification struct {
	Name    string   `toml:"name"`
	Date    string   `toml:"date"`
	Issuer  string   `toml:"issuer"`
	Bullets []string `toml:"bullets"` // optional
}

type Competition struct {
	Name     string   `toml:"name"`
	TeamName string   `toml:"team_name"`
	Date     string   `toml:"date"`
	Tags     []string `toml:"tags"`
	Bullets  []string `toml:"bullets"`
}

type Activity struct {
	Name    string   `toml:"name"`
	Tag     string   `toml:"tag"`
	Bullets []string `toml:"bullets"`
	Date    string   `toml:"date"`
}

func Load(path string) (*Resume, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}

	defer file.Close()

	d := toml.NewDecoder(file)
	d.DisallowUnknownFields()

	r := Resume{}
	err = d.Decode(&r)
	if err != nil {
		return nil, fmt.Errorf("decoding %s: %w", path, err)
	}

	return &r, nil
}

func (r *Resume) Validate() error {
	var errs []error

	// Closures
	str := func(field, value string) {
		if strings.TrimSpace(value) == "" {
			errs = append(errs, fmt.Errorf("%s is required", field))
		}
	}
	list := func(field string, value []string) {
		if len(value) == 0 {
			errs = append(errs, fmt.Errorf("%s must have at least one item", field))
		}
	}

	// [personal]
	str("personal.name", r.Personal.Name)
	str("personal.email", r.Personal.Email)
	str("personal.github", r.Personal.GitHub)
	str("personal.linkedin", r.Personal.LinkedIn)

	// [education] is optional, but if present it must be complete.
	// The nil check comes first: reading a field through a nil pointer panics.
	if e := r.Education; e != nil {
		str("education.institution", e.Institution)
		str("education.degree", e.Degree)
		list("education.distinctions", e.Distinctions)
	}

	// [skills]
	list("skills.tools", r.Skills.Tools)
	list("skills.systems", r.Skills.Systems)
	list("skills.languages", r.Skills.Languages)
	list("skills.spoken", r.Skills.Spoken)

	// [[projects]] is required and needs at least one entry.
	if len(r.Projects) == 0 {
		errs = append(errs, errors.New("projects: at least one project is required"))
	}
	for i, p := range r.Projects {
		prefix := fmt.Sprintf("projects[%d]", i)
		str(prefix+".name", p.Name)
		str(prefix+".date", p.Date)
		list(prefix+".tags", p.Tags)
		list(prefix+".bullets", p.Bullets)
	}

	// Optional lists: they may be empty, but each entry must be complete.
	for i, x := range r.Experience {
		prefix := fmt.Sprintf("experience[%d]", i)
		str(prefix+".role", x.Role)
		str(prefix+".organization", x.Organization)
		str(prefix+".period", x.Period)
		list(prefix+".bullets", x.Bullets)
	}
	for i, c := range r.Certifications {
		prefix := fmt.Sprintf("certifications[%d]", i)
		str(prefix+".name", c.Name)
		str(prefix+".date", c.Date)
		str(prefix+".issuer", c.Issuer)
	}
	for i, c := range r.Competitions {
		prefix := fmt.Sprintf("competitions[%d]", i)
		str(prefix+".name", c.Name)
		str(prefix+".team_name", c.TeamName)
		str(prefix+".date", c.Date)
		list(prefix+".bullets", c.Bullets)
	}
	for i, a := range r.Activities {
		prefix := fmt.Sprintf("activities[%d]", i)
		str(prefix+".name", a.Name)
		str(prefix+".tag", a.Tag)
		str(prefix+".date", a.Date)
		list(prefix+".bullets", a.Bullets)
	}

	return errors.Join(errs...)
}
