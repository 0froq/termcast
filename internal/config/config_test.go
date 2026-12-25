package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeConfig(t *testing.T, dir, body string) string {
	t.Helper()
	path := filepath.Join(dir, "config.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadMissingUsesDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "config.toml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.General.CwdFromTerminal {
		t.Error("CwdFromTerminal = false, want true")
	}
	if cfg.Currency.Primary != "USD" || cfg.Currency.Secondary != "CNY" {
		t.Errorf("currency = %s/%s, want USD/CNY", cfg.Currency.Primary, cfg.Currency.Secondary)
	}
	if cfg.Clipboard.MaxItems != 1000 || cfg.Clipboard.MaxAgeDays != 30 || cfg.Clipboard.MaxImageCacheMB != 500 {
		t.Errorf("clipboard defaults = %+v", cfg.Clipboard)
	}
	if cfg.Clipboard.PasteOnEnter {
		t.Error("PasteOnEnter = true, want false")
	}
	if !reflect.DeepEqual(cfg.Files.Sources, []string{"spotlight"}) {
		t.Errorf("files.sources = %v", cfg.Files.Sources)
	}
	if !reflect.DeepEqual(cfg.Files.ScanDirs, []string{"~/code"}) {
		t.Errorf("files.scan_dirs = %v", cfg.Files.ScanDirs)
	}
	if !reflect.DeepEqual(cfg.Scripts.Dirs, []string{"~/.config/termcast/scripts"}) {
		t.Errorf("scripts.dirs = %v", cfg.Scripts.Dirs)
	}
	if !reflect.DeepEqual(cfg.Plugins.Dirs, []string{"~/.config/termcast/plugins"}) {
		t.Errorf("plugins.dirs = %v", cfg.Plugins.Dirs)
	}
	if cfg.Integrations.OO != "oo" || cfg.Integrations.LO != "lo" {
		t.Errorf("integrations = %+v", cfg.Integrations)
	}
	if cfg.Keys.ActionPanel != "ctrl+k" {
		t.Errorf("action_panel = %q, want ctrl+k", cfg.Keys.ActionPanel)
	}
	if cfg.Keys.Quit != "ctrl+q" {
		t.Errorf("quit = %q, want ctrl+q", cfg.Keys.Quit)
	}
	wantPrefixes := PrefixesConfig{
		Apps: "app", Clipboard: "clip", Files: "file", Emoji: "emoji",
		Snippets: "snip", Scripts: "script", System: "sys", LO: "lo", Shell: ">", Pin: "pin",
	}
	if cfg.Prefixes != wantPrefixes {
		t.Errorf("prefixes = %+v, want %+v", cfg.Prefixes, wantPrefixes)
	}
	if cfg.Emoji.Aliases == nil {
		t.Error("Emoji.Aliases is nil, want empty map")
	}
	if cfg.Aliases == nil || len(cfg.Aliases) != 0 {
		t.Errorf("aliases = %v, want empty map", cfg.Aliases)
	}
	if !cfg.Ranking.Context || cfg.Ranking.ContextBoost != 10 || cfg.Ranking.AliasBoost != 10 {
		t.Errorf("ranking defaults = %+v, want context true, boosts 10", cfg.Ranking)
	}
}

func TestLoadPartialKeepsDefaultsAndOverrides(t *testing.T) {
	path := writeConfig(t, t.TempDir(), `
[general]
cwd_from_terminal = false
[currency]
primary = "eur"
secondary = "jpy"
[clipboard]
max_items = 50
ignore_apps = ["1Password"]
paste_on_enter = true
[files]
sources = ["scan"]
scan_dirs = ["~/code", "/tmp"]
[scripts]
dirs = ["~/bin"]
[plugins]
dirs = ["~/my-plugins"]
[integrations]
oo = "/x/oo"
lo = "/x/lo"
[keys]
action_panel = "ctrl+o"
[emoji.aliases]
"🥹" = ["感动", "破防"]
[prefixes]
clipboard = "cb"
pin = "fav"
[aliases]
"bundle:com.example.App" = [" example ", "alias", "Alias"]
"app:/Applications/Other.app" = ["other"]
[ranking]
context = false
context_boost = 4.5
alias_boost = 0
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.General.CwdFromTerminal {
		t.Error("CwdFromTerminal = true, want false")
	}
	if cfg.Currency.Primary != "EUR" || cfg.Currency.Secondary != "JPY" {
		t.Errorf("currency = %s/%s, want normalized EUR/JPY", cfg.Currency.Primary, cfg.Currency.Secondary)
	}
	if cfg.Clipboard.MaxItems != 50 || cfg.Clipboard.MaxAgeDays != 30 || cfg.Clipboard.MaxImageCacheMB != 500 {
		t.Errorf("clipboard partial = %+v", cfg.Clipboard)
	}
	if !reflect.DeepEqual(cfg.Clipboard.IgnoreApps, []string{"1Password"}) || !cfg.Clipboard.PasteOnEnter {
		t.Errorf("clipboard partial = %+v", cfg.Clipboard)
	}
	if !reflect.DeepEqual(cfg.Files.Sources, []string{"scan"}) || !reflect.DeepEqual(cfg.Files.ScanDirs, []string{"~/code", "/tmp"}) {
		t.Errorf("files = %+v", cfg.Files)
	}
	if !reflect.DeepEqual(cfg.Scripts.Dirs, []string{"~/bin"}) {
		t.Errorf("scripts = %+v", cfg.Scripts)
	}
	if !reflect.DeepEqual(cfg.Plugins.Dirs, []string{"~/my-plugins"}) {
		t.Errorf("plugins = %+v", cfg.Plugins)
	}
	if cfg.Integrations.OO != "/x/oo" || cfg.Integrations.LO != "/x/lo" {
		t.Errorf("integrations = %+v", cfg.Integrations)
	}
	if cfg.Keys.ActionPanel != "ctrl+o" {
		t.Errorf("action_panel = %q", cfg.Keys.ActionPanel)
	}
	if !reflect.DeepEqual(cfg.Emoji.Aliases["🥹"], []string{"感动", "破防"}) {
		t.Errorf("aliases = %v", cfg.Emoji.Aliases)
	}
	if cfg.Prefixes.Clipboard != "cb" || cfg.Prefixes.Files != "file" || cfg.Prefixes.Pin != "fav" {
		t.Errorf("prefixes = %+v", cfg.Prefixes)
	}
	if !reflect.DeepEqual(cfg.Aliases["bundle:com.example.App"], []string{"example", "alias"}) {
		t.Errorf("aliases = %v, want trimmed and deduped values", cfg.Aliases)
	}
	if !reflect.DeepEqual(cfg.Aliases["app:/Applications/Other.app"], []string{"other"}) {
		t.Errorf("aliases = %v, want exact candidate key preserved", cfg.Aliases)
	}
	if cfg.Ranking.Context || cfg.Ranking.ContextBoost != 4.5 || cfg.Ranking.AliasBoost != 0 {
		t.Errorf("ranking = %+v, want context false, context_boost 4.5, alias_boost 0", cfg.Ranking)
	}
}

func TestLoadSingleSpaceShellPrefix(t *testing.T) {
	path := writeConfig(t, t.TempDir(), "[prefixes]\nshell = \" \"\n")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Prefixes.Shell != " " {
		t.Fatalf("prefixes.shell = %q, want a single space", cfg.Prefixes.Shell)
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	cases := map[string]string{
		"bad toml":               "[currency\nprimary = \"USD\"",
		"bad cap code":           "[currency]\nprimary = \"US\"\n",
		"bad cap digits":         "[currency]\nsecondary = \"US1\"\n",
		"bad source":             "[files]\nsources = [\"nope\"]\n",
		"zero max items":         "[clipboard]\nmax_items = 0\n",
		"neg age":                "[clipboard]\nmax_age_days = -1\n",
		"neg image mb":           "[clipboard]\nmax_image_cache_mb = -1\n",
		"empty key":              "[keys]\naction_panel = \"\"\n",
		"empty quit":             "[keys]\nquit = \"\"\n",
		"duplicate pref":         "[prefixes]\napp = \"x\"\nclipboard = \"x\"\n",
		"duplicate shell prefix": "[prefixes]\nshell = \"app\"\n",
		"duplicate pin prefix":   "[prefixes]\npin = \"clip\"\n",
		"neg context":            "[ranking]\ncontext_boost = -1\n",
		"neg alias":              "[ranking]\nalias_boost = -0.5\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Load(writeConfig(t, t.TempDir(), body)); err == nil {
				t.Errorf("expected error for %s", name)
			}
		})
	}
}

func TestLoadDefaultPathAndExpand(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfgDir := filepath.Join(home, ".config", "termcast")
	writeConfig(t, cfgDir, "[currency]\nprimary = \"gbp\"\n")
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Currency.Primary != "GBP" || cfg.Currency.Secondary != "CNY" {
		t.Errorf("currency = %s/%s", cfg.Currency.Primary, cfg.Currency.Secondary)
	}
}
