// Package state keeps what prpr has to remember between runs that GitHub does
// not know: the pull requests the user hid or pinned, and the ones that were
// recently merged or closed. Unlike the cache, losing it loses something.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/kanywst/prpr/internal/atomicfile"
	"github.com/kanywst/prpr/internal/gh"
)

// version is bumped whenever State changes shape.
const version = 1

// MaxDone is how many finished pull requests are remembered.
const MaxDone = 50

// State is everything remembered.
type State struct {
	Version int `json:"version"`
	// Hidden maps the key of each hidden pull request to when it had last
	// been updated at that point. It stays hidden until that moves.
	Hidden map[string]time.Time `json:"hidden,omitempty"`
	// Pinned holds the keys of the pull requests kept on top.
	Pinned map[string]bool `json:"pinned,omitempty"`
	// Done are the pull requests seen leaving the list, newest first.
	Done []Done `json:"done,omitempty"`
}

// Done is one pull request that was merged or closed.
type Done struct {
	PR    gh.PR     `json:"pr"`
	State gh.State  `json:"state"`
	At    time.Time `json:"at"`
}

// Path is where the state lives: $XDG_STATE_HOME/prpr/state.json, falling back
// to ~/.local/state/prpr/state.json.
func Path() (string, error) {
	if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
		return filepath.Join(dir, "prpr", "state.json"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not find the home directory for the state file: %w", err)
	}
	return filepath.Join(home, ".local", "state", "prpr", "state.json"), nil
}

// Load reads the state at path. A missing file is an empty state. A file that
// cannot be read is an error, so that the caller does not go on to overwrite
// what is in it.
func Load(path string) (State, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return State{}, nil
	}
	if err != nil {
		return State{}, fmt.Errorf("could not read the state file: %w", err)
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return State{}, fmt.Errorf("could not read the state file %s: %w", path, err)
	}
	if s.Version != version {
		return State{}, fmt.Errorf("the state file %s is version %d, and this prpr reads version %d", path, s.Version, version)
	}
	return s, nil
}

// Merge applies what changed between base and mine to disk, which another
// prpr may have written to since base was read.
func Merge(disk, base, mine State) State {
	return State{
		Hidden: merge(disk.Hidden, base.Hidden, mine.Hidden),
		Pinned: merge(disk.Pinned, base.Pinned, mine.Pinned),
		Done:   mergeDone(mine.Done, disk.Done),
	}
}

func merge[V comparable](disk, base, mine map[string]V) map[string]V {
	out := make(map[string]V, len(disk)+1)
	maps.Copy(out, disk)
	for k := range base {
		if _, kept := mine[k]; !kept {
			delete(out, k)
		}
	}
	for k, v := range mine {
		if was, had := base[k]; !had || was != v {
			out[k] = v
		}
	}
	return out
}

// mergeDone is both lists, newest first. Nothing is ever taken off one except
// by its length.
func mergeDone(mine, disk []Done) []Done {
	out := slices.Clone(mine)
	had := make(map[string]bool, len(mine))
	for _, d := range mine {
		had[d.PR.Key()] = true
	}
	for _, d := range disk {
		if !had[d.PR.Key()] {
			out = append(out, d)
		}
	}
	slices.SortStableFunc(out, func(a, b Done) int { return b.At.Compare(a.At) })
	return out[:min(len(out), MaxDone)]
}

// Save writes s to path. The file is private to the user: it names pull
// requests in private repositories.
func Save(path string, s State) error {
	s.Version = version
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err := atomicfile.Write(path, data); err != nil {
		return fmt.Errorf("could not write the state file: %w", err)
	}
	return nil
}
