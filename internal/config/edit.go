package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

const (
	ownersKey        = "owners"
	excludeOwnersKey = "exclude_owners"
)

// SaveOwners writes owners and excluded as the owners and exclude_owners of
// the config file at path, creating the file when it is missing. A key whose
// value would not change is left alone, and so is every other line: the file
// is written by hand, and its comments and layout belong to whoever wrote it.
func SaveOwners(path string, owners, excluded []string) error {
	cfg, err := Load(path, false)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("could not read the config file: %w", err)
	}

	out := string(data)
	for _, e := range []struct {
		key       string
		was, want []string
	}{
		{ownersKey, cfg.Owners, owners},
		{excludeOwnersKey, cfg.ExcludeOwners, excluded},
	} {
		if slices.Equal(e.was, e.want) {
			continue
		}
		if out, err = setList(out, e.key, e.want); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	if out == string(data) {
		return nil
	}

	// The edit works on text, so layouts it does not know (anchors, a file in
	// one pair of braces) could come out wrong. Only write what reads back as
	// intended, with every other setting as it was.
	got, err := parse([]byte(out))
	if err != nil || !slices.Equal(got.Owners, owners) || !slices.Equal(got.ExcludeOwners, excluded) || !sameButOwners(got, cfg) {
		return fmt.Errorf("%s: could not edit the owners in this layout; please change them by hand", path)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("could not create the config directory: %w", err)
	}
	if err := replaceFile(path, []byte(out)); err != nil {
		return fmt.Errorf("could not write the config file: %w", err)
	}
	return nil
}

// replaceFile swaps in the new contents in one step, so that a crash or a full
// disk cannot leave a hand-written file torn. A symlink, into a dotfiles
// repository say, stays one: the file it points to is what gets replaced.
func replaceFile(path string, data []byte) error {
	target, err := filepath.EvalSymlinks(path)
	if errors.Is(err, fs.ErrNotExist) {
		// Nothing there to tear yet.
		return os.WriteFile(path, data, 0o600)
	}
	if err != nil {
		return err
	}
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), ".config-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), info.Mode().Perm()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}

// sameButOwners reports whether a and b agree on everything but the owners.
func sameButOwners(a, b Config) bool {
	return a.Interval == b.Interval && a.Timeout == b.Timeout && a.Lang == b.Lang &&
		a.Authored == b.Authored && a.ReviewRequests == b.ReviewRequests &&
		a.Issues == b.Issues && a.Cache == b.Cache
}

// setList returns the YAML text src with the top-level key set to items.
func setList(src, key string, items []string) (string, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
		return "", err
	}
	name, value := lookup(&doc, key)
	if name == nil {
		if src != "" && !strings.HasSuffix(src, "\n") {
			src += "\n"
		}
		return src + key + ": " + flowList(items) + "\n", nil
	}

	lines := strings.SplitAfter(src, "\n")
	if value.Kind == yaml.SequenceNode && value.Style&yaml.FlowStyle == 0 {
		return setBlock(lines, key, name, value, items), nil
	}

	// A flow list, possibly over several lines, or no value at all. Whatever
	// follows it on its last line, a comment say, stays.
	head := strings.Join(lines[:name.Line-1], "")
	rest := strings.Join(lines[name.Line-1:], "")
	if value.Kind != yaml.SequenceNode {
		_, after, _ := strings.Cut(rest, ":")
		// An explicit null (or ~) gives way to the list.
		if value.Value != "" {
			_, after, _ = strings.Cut(after, value.Value)
		}
		return head + key + ": " + flowList(items) + after, nil
	}
	before, after, _ := strings.Cut(rest, "[")
	_, after, _ = strings.Cut(after, "]")
	return head + before + flowList(items) + after, nil
}

// setBlock rewrites a list written one "- item" per line. An item that stays
// keeps its lines, along with any comment on or above it.
func setBlock(lines []string, key string, name, value *yaml.Node, items []string) string {
	last := value.Content[len(value.Content)-1].Line
	tail := strings.Join(lines[last:], "")
	if len(items) == 0 {
		return strings.Join(lines[:name.Line-1], "") + key + ": []\n" + tail
	}

	had := make(map[string]string, len(value.Content))
	from := name.Line
	for _, n := range value.Content {
		had[n.Value] = strings.Join(lines[from:n.Line], "")
		from = n.Line
	}
	var b strings.Builder
	b.WriteString(strings.Join(lines[:name.Line], ""))
	indent := strings.Repeat(" ", value.Column-1)
	for _, item := range items {
		chunk, ok := had[item]
		if !ok {
			chunk = indent + "- " + scalar(item)
		}
		b.WriteString(strings.TrimSuffix(chunk, "\n") + "\n")
	}
	return b.String() + tail
}

// lookup finds a top-level key and its value, or nils.
func lookup(doc *yaml.Node, key string) (name, value *yaml.Node) {
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, nil
	}
	pairs := doc.Content[0].Content
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i].Value == key {
			return pairs[i], pairs[i+1]
		}
	}
	return nil, nil
}

// flowList formats items as [a, b].
func flowList(items []string) string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = scalar(item)
	}
	return "[" + strings.Join(out, ", ") + "]"
}

// scalar formats s as YAML, quoted when it would otherwise read as something
// other than a string: null and 123 are valid GitHub logins.
func scalar(s string) string {
	out, err := yaml.Marshal(s)
	if err != nil {
		return s
	}
	return string(bytes.TrimSpace(out))
}
