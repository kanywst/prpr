// Command prpr is a terminal dashboard for the open pull requests across
// every GitHub owner you can see: your own account and each org you belong to.
// Press enter to open one, and watch it wave goodbye when it gets merged.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime/debug"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/kanywst/prpr/internal/cache"
	"github.com/kanywst/prpr/internal/config"
	"github.com/kanywst/prpr/internal/demo"
	"github.com/kanywst/prpr/internal/gh"
	"github.com/kanywst/prpr/internal/state"
	"github.com/kanywst/prpr/internal/ui"
)

// version is overridden at release time via -ldflags; otherwise it is read
// from the build info embedded by the Go toolchain.
var version = ""

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "prpr:", err)
		os.Exit(1)
	}
}

// ownerList collects repeatable --owner flags.
type ownerList []string

func (o *ownerList) String() string { return strings.Join(*o, ",") }

func (o *ownerList) Set(v string) error {
	for _, part := range strings.Split(v, ",") {
		if part = strings.TrimSpace(part); part != "" {
			*o = append(*o, part)
		}
	}
	return nil
}

func run(args []string) error {
	fs := flag.NewFlagSet("prpr", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprint(fs.Output(),
			"prpr — a TUI for the open GitHub pull requests you can see\n\nusage: prpr [options]\n       prpr [options] list [--json] [--cached] [filter ...]\n       prpr [--config file] owners [list | add | remove | set | reset]\n\n")
		fs.PrintDefaults()
		fmt.Fprint(fs.Output(), "\nevery option but --config, --demo and --version can also be set in the config file;\nflags win over the file.\n")
	}

	def := config.Default()
	var owners ownerList
	fs.Var(&owners, "owner", "owner to watch; repeatable and comma-separated.\ndefaults to the logged-in user and every org they belong to")
	interval := fs.Duration("interval", def.Interval, "auto-refresh interval")
	timeout := fs.Duration("timeout", def.Timeout, "timeout for a single refresh")
	lang := fs.String("lang", def.Lang, "interface language: en or ja")
	issues := fs.Bool("issues", def.Issues, "list open issues alongside the pull requests")
	useCache := fs.Bool("cache", def.Cache, "show the last list at start-up while the first refresh runs (--cache=false to turn off)")
	configPath := fs.String("config", "", "config file (default $XDG_CONFIG_HOME/prpr/config.yaml, or ~/.config/prpr/config.yaml)")
	demoMode := fs.Bool("demo", false, "run against a canned pull request list, for screenshots and recordings")
	showVersion := fs.Bool("version", false, "print the version and exit")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if *showVersion {
		fmt.Println("prpr", buildVersion())
		return nil
	}

	listing := fs.Arg(0) == "list"
	if fs.NArg() > 0 && !listing {
		if fs.Arg(0) != "owners" {
			return fmt.Errorf("unknown command %q (see prpr --help)", fs.Arg(0))
		}
		var stray error
		fs.Visit(func(f *flag.Flag) {
			if f.Name != "config" {
				stray = fmt.Errorf("--%s has no effect on prpr owners; only --config does", f.Name)
			}
		})
		if stray != nil {
			return stray
		}
		return runOwners(os.Stdout, *configPath, fs.Args()[1:])
	}

	cfg, err := loadConfig(*configPath)
	if err != nil {
		return err
	}
	// Only flags given on the command line override the file; their defaults
	// must not silently undo a setting someone wrote down.
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "owner":
			cfg.Owners = owners
		case "interval":
			cfg.Interval = *interval
		case "timeout":
			cfg.Timeout = *timeout
		case "lang":
			cfg.Lang = *lang
		case "issues":
			cfg.Issues = *issues
		case "cache":
			cfg.Cache = *useCache
		}
	})
	if err := cfg.Validate(); err != nil {
		return err
	}
	parsed, ok := ui.ParseLang(cfg.Lang)
	if !ok {
		return fmt.Errorf("lang must be en or ja (got %q)", cfg.Lang)
	}

	if listing {
		return runList(os.Stdout, os.Stderr, cfg, *demoMode, fs.Args()[1:])
	}

	fetcher, err := newFetcher(*demoMode)
	if err != nil {
		return err
	}

	uiCfg := ui.Config{
		Fetcher:        fetcher,
		Owners:         cfg.Owners,
		ExcludeOwners:  cfg.ExcludeOwners,
		Interval:       cfg.Interval,
		Timeout:        cfg.Timeout,
		Lang:           parsed,
		Authored:       cfg.Authored,
		ReviewRequests: cfg.ReviewRequests,
		TeamReviews:    cfg.TeamReviews,
		Issues:         cfg.Issues,
		Sort:           cfg.Sort,
		Cozy:           cfg.Density == "cozy",
		Icons:          cfg.Icons,
		Preview:        cfg.Preview,
		Still:          !cfg.Motion,
		Notify:         cfg.Notify,
	}
	// The demo's pull requests are made up, so it only ever copies the prompt.
	if !*demoMode {
		uiCfg.Agent = agentCommand(cfg.Agent, exec.LookPath)
	}
	// The demo never touches the cache: its fixtures would overwrite the real
	// list, and a recording must not start from whatever was cached.
	if cfg.Cache && !*demoMode {
		wireCache(&uiCfg)
	}
	if !*demoMode {
		if err := wireState(&uiCfg); err != nil {
			return err
		}
	}
	model := ui.New(uiCfg)

	if _, err := tea.NewProgram(model).Run(); err != nil {
		return fmt.Errorf("the TUI stopped: %w", err)
	}
	return nil
}

// agentCommand is the coding agent to hand pull requests to: the configured
// one, or else the first known one that is installed. It is nil without any.
func agentCommand(configured string, lookPath func(string) (string, error)) []string {
	if words := strings.Fields(configured); len(words) > 0 {
		return words
	}
	for _, name := range []string{"claude", "codex"} {
		if _, err := lookPath(name); err == nil {
			return []string{name}
		}
	}
	return nil
}

// loadConfig reads the config file named by --config, or the default one when
// it exists.
func loadConfig(path string) (config.Config, error) {
	if path != "" {
		return config.Load(path, true)
	}
	path, err := config.Path()
	if err != nil {
		return config.Config{}, err
	}
	return config.Load(path, false)
}

// wireCache hands the model the list the previous run left behind, and a way
// to store the next one. A cache that cannot be located is skipped: it is a
// head start, not something prpr needs to run.
func wireCache(c *ui.Config) {
	path, err := cache.Path()
	if err != nil {
		return
	}
	if snap, ok := cache.Load(path); ok {
		c.Cached = &snap
	}
	c.SaveCache = func(s cache.Snapshot) error { return cache.Save(path, s) }
}

// wireState hands the model what earlier runs remembered, and a way to store
// what this one adds. An unreadable file stops prpr rather than being replaced:
// what it holds cannot be fetched again.
func wireState(c *ui.Config) error {
	path, err := state.Path()
	if err != nil {
		return err
	}
	if c.State, err = state.Load(path); err != nil {
		return err
	}
	// Another prpr may be open, so only what changed here is written. The model
	// never runs two saves at once.
	base := c.State
	c.SaveState = func(s state.State) error {
		disk, err := state.Load(path)
		if err != nil {
			return err
		}
		if err := state.Save(path, state.Merge(disk, base, s)); err != nil {
			return err
		}
		base = s
		return nil
	}
	return nil
}

// newFetcher picks the live GitHub client, or the fixture one behind --demo.
func newFetcher(demoMode bool) (ui.Fetcher, error) {
	if demoMode {
		return demo.New(), nil
	}
	return gh.New()
}

// buildVersion reports the release version, falling back to whatever the Go
// toolchain stamped into the binary.
func buildVersion() string {
	if version != "" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return "(devel)"
	}
	return info.Main.Version
}
