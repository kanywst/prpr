package main

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/kanywst/prpr/internal/config"
)

const ownersUsage = `prpr owners — choose which owners prpr watches

usage: prpr [--config file] owners [command]

  list              show the owners in the config file (the default)
  set <owner>...    watch exactly these owners
  add <owner>...    watch these as well
  remove <owner>... stop watching these
  reset             go back to discovering them: you and every org you belong to

owners can be separated by spaces or commas. while they are discovered,
remove hides an org and add brings it back.
`

// listCommand is what a bare "prpr owners" runs.
const listCommand = "list"

// helpArgs all ask for the usage text.
var helpArgs = []string{"help", "-h", "-help", "--help"}

// loginPattern is what a GitHub login can look like. The underscore is there
// for enterprise managed users.
var loginPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// runOwners shows or edits the owners in the config file.
func runOwners(w io.Writer, path string, args []string) error {
	cmd := listCommand
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	if slices.Contains(helpArgs, cmd) {
		_, err := fmt.Fprint(w, ownersUsage)
		return err
	}

	for _, a := range append([]string{cmd}, args...) {
		if strings.HasPrefix(a, "-") {
			return fmt.Errorf("owners takes no option %s; --config goes before owners", a)
		}
	}
	names, err := parseOwners(args)
	if err != nil {
		return err
	}
	switch cmd {
	case listCommand, "reset":
		if len(names) > 0 {
			return fmt.Errorf("owners %s takes no owners", cmd)
		}
	case "set", "add", "remove":
		if len(names) == 0 {
			return fmt.Errorf("owners %s needs at least one owner", cmd)
		}
	default:
		return fmt.Errorf("unknown command \"owners %s\" (see prpr owners --help)", cmd)
	}

	// A mistyped --config is worth reporting when there is nothing to show;
	// the editing commands create the file instead.
	required := path != "" && cmd == listCommand
	if path == "" {
		if path, err = config.Path(); err != nil {
			return err
		}
	}
	cfg, err := config.Load(path, required)
	if err != nil {
		return err
	}

	owners, excluded := cfg.Owners, cfg.ExcludeOwners
	switch cmd {
	case "set":
		owners = names
	case "reset":
		owners = nil
	case "add":
		owners, excluded, err = addOwners(owners, excluded, names)
	case "remove":
		owners, excluded, err = removeOwners(owners, excluded, names)
	}
	if err != nil {
		return err
	}
	if cmd != listCommand {
		if err := config.SaveOwners(path, owners, excluded); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintln(w, describeOwners(owners, excluded))
	return err
}

// addOwners adds names to the pinned owners. With none pinned, every org is
// already watched but the excluded ones, so adding means no longer excluding.
// Pinning the name instead would drop every other owner from the list.
func addOwners(owners, excluded, names []string) (newOwners, newExcluded []string, err error) {
	if len(owners) > 0 {
		return union(owners, names), excluded, nil
	}
	for _, n := range names {
		if !containsLogin(excluded, n) {
			return nil, nil, fmt.Errorf("the owners are discovered (you and every org you belong to), and %s is not excluded from them; "+
				"use prpr owners set to watch only the owners you name", n)
		}
	}
	return owners, without(excluded, names), nil
}

// removeOwners drops names from the pinned owners, or excludes them from the
// discovered ones when none are pinned.
func removeOwners(owners, excluded, names []string) (newOwners, newExcluded []string, err error) {
	if len(owners) == 0 {
		return owners, union(excluded, names), nil
	}
	for _, n := range names {
		if !containsLogin(owners, n) {
			return nil, nil, fmt.Errorf("%s is not one of the owners (%s)", n, strings.Join(owners, ", "))
		}
	}
	left := without(owners, names)
	if len(left) == 0 {
		// An empty list means discovery: the opposite of what was asked for.
		return nil, nil, errors.New("that would leave no owners; use prpr owners reset to go back to discovering them")
	}
	return left, excluded, nil
}

// describeOwners says what prpr will watch.
func describeOwners(owners, excluded []string) string {
	switch {
	case len(owners) > 0:
		return "watching: " + strings.Join(owners, ", ")
	case len(excluded) > 0:
		return "watching: you and every org you belong to, except " + strings.Join(excluded, ", ")
	default:
		return "watching: you and every org you belong to"
	}
}

// parseOwners splits and checks the owners given as arguments, dropping
// repeats.
func parseOwners(args []string) ([]string, error) {
	var list ownerList
	for _, a := range args {
		if err := list.Set(a); err != nil {
			return nil, err
		}
	}
	for _, o := range list {
		if !loginPattern.MatchString(o) {
			return nil, fmt.Errorf("%q is not a GitHub user or org name", o)
		}
	}
	return union(nil, list), nil
}

// containsLogin ignores case, as GitHub does.
func containsLogin(list []string, login string) bool {
	return slices.ContainsFunc(list, func(o string) bool { return strings.EqualFold(o, login) })
}

// union is a followed by whatever b has that it does not.
func union(a, b []string) []string {
	out := slices.Clone(a)
	for _, o := range b {
		if !containsLogin(out, o) {
			out = append(out, o)
		}
	}
	return out
}

// without is list minus drop.
func without(list, drop []string) []string {
	return slices.DeleteFunc(slices.Clone(list), func(o string) bool { return containsLogin(drop, o) })
}
