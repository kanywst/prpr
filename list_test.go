package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/kanywst/prpr/internal/config"
)

func TestListDemo(t *testing.T) {
	var out, warn bytes.Buffer
	if err := runList(&out, &warn, config.Default(), true, []string{"--json", "needs:fix"}); err != nil {
		t.Fatal(err)
	}
	var got []listed
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Next != "fix-checks" || !got[0].Yours || got[0].StackedOn != 128 {
		t.Errorf("list --json needs:fix = %+v", got)
	}

	out.Reset()
	if err := runList(&out, &warn, config.Default(), true, []string{"is:draft"}); err != nil {
		t.Fatal(err)
	}
	if fields := strings.Split(strings.TrimSpace(out.String()), "\t"); len(fields) != 5 || fields[1] != "kanywst/prpr#12" {
		t.Errorf("piped list = %q, want one line of five fields", out.String())
	}

	out.Reset()
	if err := runList(&out, &warn, config.Default(), true, []string{"--json", "nothing-matches-this"}); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != "[]" {
		t.Errorf("an empty list = %q, want []", out.String())
	}
}

func TestListCachedWithoutACacheFails(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	var out, warn bytes.Buffer
	if err := runList(&out, &warn, config.Default(), false, []string{"--cached"}); err == nil || out.Len() > 0 {
		t.Errorf("err = %v, output %q; want an error and nothing else", err, out.String())
	}
}
