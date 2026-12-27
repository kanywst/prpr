package state

import (
	"maps"
	"os"
	"path/filepath"
	"runtime"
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
	// Windows has no Unix permission bits to check.
	if runtime.GOOS == "windows" {
		return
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

func TestMergeKeepsWhatAnotherPrprWrote(t *testing.T) {
	at := time.Unix(1000, 0)
	done := func(n int, at time.Time) Done { return Done{PR: gh.PR{Repo: "o/r", Number: n}, At: at} }
	base := State{Pinned: map[string]bool{"a": true, "b": true}, Hidden: map[string]time.Time{"h": at}}
	disk := State{Pinned: map[string]bool{"a": true, "b": true, "theirs": true}, Done: []Done{done(1, at)}}
	mine := State{
		Pinned: map[string]bool{"b": true, "ours": true}, Hidden: map[string]time.Time{"h": at},
		Done: []Done{done(2, at.Add(time.Hour))},
	}

	got := Merge(disk, base, mine)
	if want := map[string]bool{"b": true, "theirs": true, "ours": true}; !maps.Equal(got.Pinned, want) {
		t.Errorf("pinned = %v, want %v", got.Pinned, want)
	}
	if len(got.Hidden) != 0 {
		t.Errorf("hidden = %v, want what the other one put back to stay back", got.Hidden)
	}
	if len(got.Done) != 2 || got.Done[0].PR.Number != 2 {
		t.Errorf("done = %v, want #2 and then #1", got.Done)
	}
}
