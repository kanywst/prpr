package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunOwners(t *testing.T) {
	tests := []struct {
		name, in, args string
		out, file      string // file defaults to in
		err            string
	}{
		{name: "list discovered", out: "you and every org you belong to\n"},
		{name: "list pinned", in: "owners: [a, b]\n", args: "list", out: "watching: a, b\n"},
		{name: "set", args: "set a,b c A", out: "watching: a, b, c\n", file: "owners: [a, b, c]\n"},
		{name: "add", in: "owners: [a]\n", args: "add A b", out: "watching: a, b\n", file: "owners: [a, b]\n"},
		{name: "remove ignores case", in: "owners: [Acme, b]\n", args: "remove acme", out: "watching: b\n", file: "owners: [b]\n"},
		{name: "reset", in: "owners: [a]\n", args: "reset", out: "every org you belong to\n", file: "owners: []\n"},
		{name: "remove while discovering", args: "remove NixOS", out: "except NixOS\n", file: "exclude_owners: [NixOS]\n"},
		{name: "add back while discovering", in: "exclude_owners: [NixOS]\n", args: "add nixos", out: "every org you belong to\n", file: "exclude_owners: []\n"},
		{name: "add while discovering", args: "add a", err: "prpr owners set"},
		{name: "remove a stranger", in: "owners: [a]\n", args: "remove b", err: "b is not one of the owners"},
		{name: "remove the last", in: "owners: [a]\n", args: "remove a", err: "leave no owners"},
		{name: "bad name", args: "set a/b", err: "not a GitHub user or org name"},
		{name: "nothing to set", args: "set", err: "at least one owner"},
		{name: "option after the command", args: "--config x", err: "--config goes before owners"},
		{name: "option among the owners", args: "add --config x", err: "--config goes before owners"},
		{name: "unknown command", args: "frob a", err: "unknown command"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(path, []byte(tt.in), 0o600); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			err := runOwners(&out, path, strings.Fields(tt.args))
			if tt.err == "" && err != nil {
				t.Fatal(err)
			}
			if tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)) {
				t.Errorf("err = %v, want one mentioning %q", err, tt.err)
			}
			if !strings.HasSuffix(out.String(), tt.out) {
				t.Errorf("output = %q, want it to end in %q", out.String(), tt.out)
			}
			want := tt.file
			if want == "" {
				want = tt.in
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != want {
				t.Errorf("file = %q, want %q", got, want)
			}
		})
	}
}

func TestRunOwnersExplicitConfigMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.yaml")
	if err := run([]string{"--config", path, "owners"}); err == nil {
		t.Error("listing a --config that does not exist succeeded")
	}
	if err := run([]string{"--config", path, "owners", "set", "a"}); err != nil {
		t.Errorf("set did not create the file: %v", err)
	}
}

func TestRunOwnersRejectsOtherFlags(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	err := run([]string{"--config", path, "--owner", "b", "owners", "set", "a"})
	if err == nil || !strings.Contains(err.Error(), "--owner has no effect") {
		t.Errorf("err = %v", err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("the config file was written anyway")
	}
}

func TestRunRejectsUnknownCommands(t *testing.T) {
	if err := run([]string{"owner"}); err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("err = %v", err)
	}
}
