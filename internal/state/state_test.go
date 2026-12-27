package state

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kanywst/prpr/internal/gh"
)

func TestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prpr", "state.json")
	if s, err := Load(path); err != nil || len(s.Done) != 0 {
		t.Fatalf("Load(missing) = %+v, %v; want an empty state", s, err)
	}
	at := time.Now().UTC().Truncate(time.Second)
	in := State{
		Hidden: map[string]time.Time{"o/r#1": at},
		Pinned: map[string]bool{"o/r#2": true},
		Done:   []Done{{PR: gh.PR{Repo: "o/r", Number: 3}, State: gh.StateMerged, At: at}},
	}
	if err := Save(path, in); err != nil {
		t.Fatal(err)
	}
	out, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Hidden["o/r#1"].Equal(at) || !out.Pinned["o/r#2"] || len(out.Done) != 1 || out.Done[0].PR.Key() != "o/r#3" {
		t.Errorf("Load = %+v, want what was saved", out)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Errorf("mode = %v, want it private", info.Mode())
	}
}

func TestAnUnreadableFileIsReported(t *testing.T) {
	// Starting empty would overwrite it on the next change.
	for _, content := range []string{"{", `{"version": 99}`} {
		path := filepath.Join(t.TempDir(), "state.json")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Errorf("Load(%q) succeeded", content)
		}
	}
}
