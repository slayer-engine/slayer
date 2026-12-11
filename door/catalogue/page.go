package catalogue

import (
	"bytes"
	_ "embed"
	"html/template"
	"os"
	"path/filepath"
	"slices"

	"github.com/slayer-engine/assets/icons"
)

//go:embed page.html
var pageRaw string

//go:embed page.css
var pageCSS []byte

// Groups supplies a stable filter list without changing the card order.
//
//ninja:vow waste html/template resolves this exported method by name
func (book book) Groups() []string {
	seen := map[string]bool{}
	var groups []string
	for _, card := range book.Cards {
		if !seen[card.Entry.Group] {
			groups = append(groups, card.Entry.Group)
			seen[card.Entry.Group] = true
		}
	}
	slices.Sort(groups)
	return groups
}

type catalogueFamily struct {
	Name  string
	Cards []int
}

type catalogueSection struct {
	Name     string
	Families []catalogueFamily
}

// Sections supplies the shared section and family order for HTML and PDF.
//
//ninja:vow waste html/template resolves this exported method by name
func (book book) Sections() []catalogueSection {
	var sections []catalogueSection
	for _, group := range book.Groups() {
		byFamily := map[string][]int{}
		var names []string
		for index, card := range book.Cards {
			if card.Entry.Group != group {
				continue
			}
			name := card.Entry.Family
			if _, seen := byFamily[name]; !seen {
				names = append(names, name)
			}
			byFamily[name] = append(byFamily[name], index)
		}
		slices.Sort(names)
		section := catalogueSection{Name: group}
		for _, family := range names {
			section.Families = append(section.Families, catalogueFamily{family, byFamily[family]})
		}
		sections = append(sections, section)
	}
	return sections
}

// HasFamilies reports whether the section lists any named family.
func (section catalogueSection) HasFamilies() bool {
	return len(section.Families) > 0 && section.Families[len(section.Families)-1].Name != ""
}

// HasQuickKind reports whether a quick-detail specimen link exists in this book.
func (book book) HasQuickKind(kind string) bool {
	for _, card := range book.Cards {
		if card.Entry.Kind == kind && card.Detail == "quick" {
			return true
		}
	}
	return false
}

// write keeps pending and failed entries visible when a run stops early.
func (book book) write(directory string) error {
	page, err := template.New("catalogue").Parse(pageRaw)
	if err != nil {
		return err
	}
	var output bytes.Buffer
	if err := page.Execute(&output, book); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(directory, "index.html"),
		output.Bytes(), artifactMode); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(directory, "catalogue.css"),
		pageCSS, artifactMode); err != nil {
		return err
	}
	return writeJSON(filepath.Join(directory, "catalogue.json"), book)
}

// writeIcons keeps the book's artwork independent of the installed binary.
func writeIcons(directory string) error {
	for _, dark := range []bool{false, true} {
		name := "icon-light.png"
		if dark {
			name = "icon-dark.png"
		}
		raw, err := icons.PNG(dark)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(directory, name),
			raw, artifactMode); err != nil {
			return err
		}
	}
	return nil
}
