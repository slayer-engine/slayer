package authoring

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

const (
	// MaxYAMLBytes bounds an authoring document, in YAML or as yaz.yaml.
	MaxYAMLBytes = 8 << 20
	// maxRecords bounds every mapping and sequence in a document.
	maxRecords = 1024
)

// DecodeYAML reads exactly one bounded authoring document.
func DecodeYAML(in io.Reader) (Document, error) {
	data, err := readBounded(in, MaxYAMLBytes)
	if err != nil {
		return Document{}, fmt.Errorf("read YAML: %w", err)
	}
	return decodeYAML(data)
}

// decodeYAML reads one document from bytes: UTF-8, one YAML document,
// the node checks, known fields only, and then Validate.
func decodeYAML(data []byte) (Document, error) {
	if !utf8.Valid(data) {
		return Document{}, fmt.Errorf("authoring YAML must be UTF-8")
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var node yaml.Node
	if err := dec.Decode(&node); err != nil {
		return Document{}, fmt.Errorf("read YAML document: %w", err)
	}
	if err := dec.Decode(&yaml.Node{}); err != io.EOF {
		return Document{}, fmt.Errorf("expected one YAML document, got additional content: %v", err)
	}
	if err := checkNode(&node, 0); err != nil {
		return Document{}, err
	}

	var doc Document
	dec = yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err != nil {
		return Document{}, fmt.Errorf("decode authoring fields: %w", err)
	}
	if err := doc.Validate(); err != nil {
		return Document{}, err
	}
	return doc, nil
}

// checkNode refuses YAML the format does not take: deep nesting, anchors,
// aliases, tags, merges and nulls, oversized groups, keys that are not
// text, empty values, and scalars of a tag their key does not take.
func checkNode(node *yaml.Node, depth int) error {
	if depth > 8 {
		return fmt.Errorf("YAML nesting exceeds the authoring format at line %d", node.Line)
	}
	if node.Anchor != "" || node.Kind == yaml.AliasNode ||
		node.Style&yaml.TaggedStyle != 0 || node.ShortTag() == "!!merge" || node.ShortTag() == "!!null" {
		return fmt.Errorf("unsupported YAML feature at line %d", node.Line)
	}
	if node.Kind == yaml.MappingNode {
		if len(node.Content)/2 > maxRecords {
			return fmt.Errorf("mapping exceeds %d entries at line %d", maxRecords, node.Line)
		}
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			if key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" {
				return fmt.Errorf("expected a string key at line %d", key.Line)
			}
			value := node.Content[i+1]
			if value.Kind == yaml.ScalarNode {
				tags := scalarTags(depth, key.Value)
				if !slices.Contains(tags, value.ShortTag()) {
					return fmt.Errorf("expected %s for %q at line %d",
						strings.Join(tags, " or "), key.Value, value.Line)
				}
				if value.Value == "" {
					return fmt.Errorf("empty value for %q at line %d", key.Value, value.Line)
				}
				if depth == whenDepth && key.Value == "timeofday" &&
					!plainClock.MatchString(value.Value) {
					return fmt.Errorf("timeofday takes a plain integer, hhmm "+
						"with no leading zero, not %q at line %d", value.Value, value.Line)
				}
			}
		}
	}
	if node.Kind == yaml.SequenceNode {
		if len(node.Content) > maxRecords {
			return fmt.Errorf("sequence exceeds %d entries at line %d", maxRecords, node.Line)
		}
		for _, child := range node.Content {
			if child.Kind != yaml.ScalarNode || child.ShortTag() != "!!str" {
				return fmt.Errorf("expected a string path segment at line %d", child.Line)
			}
		}
	}
	for _, child := range node.Content {
		if err := checkNode(child, depth+1); err != nil {
			return err
		}
	}
	return nil
}

// The depths at which the document's numbered and dated keys sit: the
// root mapping, a record within a group, a camera's when, and the offset
// within a when.
const (
	rootDepth   = 1
	recordDepth = 3
	whenDepth   = 4
	offsetDepth = 5
)

// plainClock is a when's clock time as a plain decimal integer: no
// leading zero, which YAML reads as octal or as a float, no sign, no base.
var plainClock = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)

// scalarTags are the YAML tags a scalar may carry under a key at a depth.
// The version, a generator's seed and count, and a when's clock time are
// integers. A when's offset value is a number and its date is text or a
// timestamp, as the scene keys of those names take them. All else is text.
func scalarTags(depth int, key string) []string {
	switch {
	case depth == rootDepth && key == "version",
		depth == recordDepth && (key == "seed" || key == "count"):
		return []string{"!!int"}
	case depth == whenDepth && key == "timeofday":
		return []string{"!!int"}
	case depth == offsetDepth && key == "value":
		return []string{"!!int", "!!float"}
	case depth == whenDepth && key == "date":
		return []string{"!!str", "!!timestamp"}
	}
	return []string{"!!str"}
}

// EncodeYAML writes a validated document with stable field and map order.
func EncodeYAML(out io.Writer, doc Document) error {
	data, err := encodeYAML(doc)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, bytes.NewReader(data))
	return err
}

// encodeYAML is a validated document as bounded YAML.
func encodeYAML(doc Document) ([]byte, error) {
	if err := doc.Validate(); err != nil {
		return nil, err
	}
	data, err := yaml.Marshal(doc)
	if err != nil {
		return nil, err
	}
	if len(data) > MaxYAMLBytes {
		return nil, fmt.Errorf("YAML exceeds %d bytes", MaxYAMLBytes)
	}
	return data, nil
}

// readBounded reads all of in, refusing more than max bytes.
func readBounded(in io.Reader, max int) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(in, int64(max)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > max {
		return nil, fmt.Errorf("input exceeds %d bytes", max)
	}
	return data, nil
}
