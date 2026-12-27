package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveOwnersKeepsTheRestOfTheFile(t *testing.T) {
	tests := []struct {
		name, in string
		owners   []string
		excluded []string
		want     string
	}{
		{"empty file", "", []string{"a", "b"}, nil, "owners: [a, b]\n"},
		{"key missing", "# mine\n\nlang: ja", []string{"a"}, nil, "# mine\n\nlang: ja\nowners: [a]\n"},
		{"flow", "# who\nowners: [a, b] # note\n\nlang: ja\n", []string{"b", "c"}, nil, "# who\nowners: [b, c] # note\n\nlang: ja\n"},
		{"flow over lines", "owners: [\n  a,\n  b,\n]\nlang: ja\n", []string{"a"}, nil, "owners: [a]\nlang: ja\n"},
		{"null", "owners: # none\nlang: ja\n", []string{"a"}, nil, "owners: [a] # none\nlang: ja\n"},
		{"explicit null", "owners: null # none\nlang: ja\n", []string{"a"}, nil, "owners: [a] # none\nlang: ja\n"},
		{"tilde", "owners: ~\n", []string{"a"}, nil, "owners: [a]\n"},
		{
			"block", "owners:\n  # work\n  - a # x\n\n  # play\n  - b\n\n# language\nlang: ja\n",
			[]string{"b", "c"}, nil,
			"owners:\n\n  # play\n  - b\n  - c\n\n# language\nlang: ja\n",
		},
		{"block without a final newline", "owners:\n- a", []string{"a", "b"}, nil, "owners:\n- a\n- b\n"},
		{"block emptied", "owners:\n  - a\nlang: ja\n", nil, nil, "owners: []\nlang: ja\n"},
		{"both keys", "exclude_owners: [x]\nowners: [a]\n", []string{"b"}, []string{"z"}, "exclude_owners: [z]\nowners: [b]\n"},
		{"names YAML would misread", "", []string{"null", "123", "0-draft"}, nil, "owners: [\"null\", \"123\", 0-draft]\n"},
		{"alias", "owners: &o [a]\nexclude_owners: *o\n", []string{"b"}, []string{"c"}, "owners: &o [b]\nexclude_owners: [c]\n"},
		{"unchanged", "owners:   [ a ]\n", []string{"a"}, nil, "owners:   [ a ]\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeConfig(t, tt.in)
			if err := SaveOwners(path, tt.owners, tt.excluded); err != nil {
				t.Fatal(err)
			}
			if got := readFile(t, path); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestSaveOwnersRefusesWhatItCannotEdit(t *testing.T) {
	for _, body := range []string{
		"{lang: ja}\n",
		"lang: ja\n---\n",
		"intervall: 30s\n",
	} {
		path := writeConfig(t, body)
		if err := SaveOwners(path, []string{"b"}, []string{"c"}); err == nil {
			t.Errorf("SaveOwners on %q succeeded, leaving %q", body, readFile(t, path))
		}
		if got := readFile(t, path); got != body {
			t.Errorf("a refused edit changed %q to %q", body, got)
		}
	}
}

func TestSaveOwnersCreatesTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prpr", "config.yaml")
	if err := SaveOwners(path, []string{"a"}, nil); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, path); got != "owners: [a]\n" {
		t.Errorf("got %q", got)
	}
}

func TestSaveOwnersWritesThroughASymlink(t *testing.T) {
	target := writeConfig(t, "owners: [a]\n")
	link := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlinks are not available:", err)
	}
	if err := SaveOwners(link, []string{"b"}, nil); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, target); got != "owners: [b]\n" {
		t.Errorf("the link's target holds %q", got)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the symlink was replaced: %v, %v", info, err)
	}
	left, err := os.ReadDir(filepath.Dir(target))
	if err != nil || len(left) != 1 {
		t.Errorf("temporary files were left behind: %v, %v", left, err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
