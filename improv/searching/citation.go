package searching

import (
	"fmt"
	"path/filepath"

	"github.com/slayer-engine/slayer/session"
	"gopkg.in/yaml.v3"
)

// sourceCitation names data the way a set does: `from` is a key in
// sources.yaml and `file` is a path inside that source on the shelf. With
// no file the source's own file is meant.
type sourceCitation struct {
	From string `yaml:"from" json:"from"`
	File string `yaml:"file,omitempty" json:"file,omitempty"`
}

// UnmarshalYAML reads a citation and refuses a bare path, saying what to
// write instead, and a key it does not know.
func (cited *sourceCitation) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		return fmt.Errorf("line %d: %q is a path, and a path is no longer "+
			"accepted here, absolute or not: cite the source as "+
			"{from: <key in sources.yaml>, file: <path inside the source>}",
			node.Line, node.Value)
	}
	var fields map[string]string
	if err := node.Decode(&fields); err != nil {
		return err
	}
	for key, value := range fields {
		switch key {
		case "from":
			cited.From = value
		case "file":
			cited.File = value
		default:
			return fmt.Errorf("line %d: the key %q is not from or file",
				node.Line, key)
		}
	}
	return cited.check()
}

// check refuses a citation with no key, or a file that is not a path
// inside the source.
func (cited *sourceCitation) check() error {
	if cited.From == "" {
		return fmt.Errorf("a cited source needs from: a key in sources.yaml")
	}
	if cited.File != "" && !filepath.IsLocal(cited.File) {
		return fmt.Errorf("file %q is not a path inside the source %s",
			cited.File, cited.From)
	}
	return nil
}

// path is where the cited file is on the shelf. near is the folder of the
// set; empty is the folder slayer is run in.
func (cited *sourceCitation) path(near string) (string, error) {
	return session.SourcePath(cited.From, cited.File, near)
}
