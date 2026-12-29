package main

import (
	"os/exec"
	"slices"
	"testing"
)

func TestAgentCommand(t *testing.T) {
	installed := func(names ...string) func(string) (string, error) {
		return func(name string) (string, error) {
			if slices.Contains(names, name) {
				return name, nil
			}
			return "", exec.ErrNotFound
		}
	}
	for _, tt := range []struct {
		configured string
		installed  []string
		want       []string
	}{
		{"codex --search", []string{"claude"}, []string{"codex", "--search"}},
		{"", []string{"claude", "codex"}, []string{"claude"}},
		{"", []string{"codex"}, []string{"codex"}},
		{" ", nil, nil},
	} {
		if got := agentCommand(tt.configured, installed(tt.installed...)); !slices.Equal(got, tt.want) {
			t.Errorf("agentCommand(%q) with %v = %q, want %q", tt.configured, tt.installed, got, tt.want)
		}
	}
}
