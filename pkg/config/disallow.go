package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"
)

// DisallowEntry represents a single element of a rule's disallow list.
type DisallowEntry struct {
	path    Package
	replace string
}

// Path returns the import path pattern that is disallowed.
func (d DisallowEntry) Path() Package {
	return d.path
}

// Replace returns the package that should be used instead of imports matching Path (optional).
func (d DisallowEntry) Replace() string {
	return d.replace
}

func (d DisallowEntry) toDTO() disallowEntry {
	return disallowEntry{
		Path:    d.Path().toDTO(),
		Replace: d.Replace(),
	}
}

var errDisallowPathRequired = errors.New(`disallow entry requires a non-empty "path"`)

// disallowEntry is the serialized form of DisallowEntry.
// It is written either as a plain string pattern or as an object with "path" and optional "replace".
type disallowEntry struct {
	Path    pack
	Replace string
}

// disallowObject is the object form of disallowEntry.
type disallowObject struct {
	Path    pack   `json:"path" yaml:"path"`
	Replace string `json:"replace,omitempty" yaml:"replace,omitempty"`
}

func (d disallowEntry) toDisallowEntry() DisallowEntry {
	return DisallowEntry{
		path:    d.Path.toPackage(),
		replace: d.Replace,
	}
}

func (d *disallowEntry) fromObject(o disallowObject) error {
	if o.Path == "" {
		return errDisallowPathRequired
	}
	d.Path = o.Path
	d.Replace = o.Replace
	return nil
}

// UnmarshalJSON accepts either a string pattern or an object with "path" and optional "replace".
func (d *disallowEntry) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return fmt.Errorf("invalid disallow entry")
	}
	switch trimmed[0] {
	case '"':
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*d = disallowEntry{Path: pack(s)}
		return nil
	case '{':
		var o disallowObject
		if err := json.Unmarshal(trimmed, &o); err != nil {
			return err
		}
		return d.fromObject(o)
	default:
		return fmt.Errorf("invalid disallow entry %s: must be a string or an object", trimmed)
	}
}

// MarshalJSON writes a plain string when replace is empty, and an object otherwise.
func (d disallowEntry) MarshalJSON() ([]byte, error) {
	if d.Replace == "" {
		return json.Marshal(string(d.Path))
	}
	return json.Marshal(disallowObject(d))
}

// UnmarshalYAML accepts either a string scalar or a mapping with "path" and optional "replace".
func (d *disallowEntry) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.AliasNode && node.Alias != nil {
		return d.UnmarshalYAML(node.Alias)
	}
	switch node.Kind {
	case yaml.ScalarNode:
		if node.ShortTag() != "!!str" {
			return fmt.Errorf("line %d: invalid disallow entry %q: must be a string or a mapping", node.Line, node.Value)
		}
		*d = disallowEntry{Path: pack(node.Value)}
		return nil
	case yaml.MappingNode:
		var o disallowObject
		if err := node.Decode(&o); err != nil {
			return err
		}
		if err := d.fromObject(o); err != nil {
			return fmt.Errorf("line %d: %w", node.Line, err)
		}
		return nil
	default:
		return fmt.Errorf("line %d: invalid disallow entry: must be a string or a mapping", node.Line)
	}
}

// MarshalYAML writes a plain string when replace is empty, and a mapping otherwise.
func (d disallowEntry) MarshalYAML() (any, error) {
	if d.Replace == "" {
		return string(d.Path), nil
	}
	return disallowObject(d), nil
}
