package config

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/0froq/termcast/internal/paths"
)

type Config struct {
	General      GeneralConfig       `toml:"general"`
	Currency     CurrencyConfig      `toml:"currency"`
	Clipboard    ClipboardConfig     `toml:"clipboard"`
	Files        FilesConfig         `toml:"files"`
	Scripts      ScriptsConfig       `toml:"scripts"`
	Plugins      PluginsConfig       `toml:"plugins"`
	Integrations IntegrationsConfig  `toml:"integrations"`
	Keys         KeysConfig          `toml:"keys"`
	Emoji        EmojiConfig         `toml:"emoji"`
	Prefixes     PrefixesConfig      `toml:"prefixes"`
	Aliases      map[string][]string `toml:"aliases"`
	Ranking      RankingConfig       `toml:"ranking"`
}

type GeneralConfig struct {
	CwdFromTerminal bool `toml:"cwd_from_terminal"`
}

type CurrencyConfig struct {
	Primary   string `toml:"primary"`
	Secondary string `toml:"secondary"`
}

type ClipboardConfig struct {
	MaxItems        int      `toml:"max_items"`
	MaxAgeDays      int      `toml:"max_age_days"`
	MaxImageCacheMB int      `toml:"max_image_cache_mb"`
	IgnoreApps      []string `toml:"ignore_apps"`
	PasteOnEnter    bool     `toml:"paste_on_enter"`
}

type FilesConfig struct {
	Sources  []string `toml:"sources"`
	ScanDirs []string `toml:"scan_dirs"`
}

type ScriptsConfig struct {
	Dirs []string `toml:"dirs"`
}

type PluginsConfig struct {
	Dirs []string `toml:"dirs"`
}

type IntegrationsConfig struct {
	OO string `toml:"oo"`
	LO string `toml:"lo"`
}

type KeysConfig struct {
	ActionPanel string `toml:"action_panel"`
	Quit        string `toml:"quit"`
}

type EmojiConfig struct {
	Aliases map[string][]string `toml:"aliases"`
}

type PrefixesConfig struct {
	Apps      string `toml:"app"`
	Clipboard string `toml:"clipboard"`
	Files     string `toml:"files"`
	Emoji     string `toml:"emoji"`
	Snippets  string `toml:"snippets"`
	Scripts   string `toml:"scripts"`
	System    string `toml:"system"`
	LO        string `toml:"lo"`
	Shell     string `toml:"shell"`
	Pin       string `toml:"pin"`
}

type RankingConfig struct {
	Context      bool    `toml:"context"`
	ContextBoost float64 `toml:"context_boost"`
	AliasBoost   float64 `toml:"alias_boost"`
}

func Default() Config {
	return Config{
		General: GeneralConfig{CwdFromTerminal: true},
		Currency: CurrencyConfig{
			Primary:   "USD",
			Secondary: "CNY",
		},
		Clipboard: ClipboardConfig{
			MaxItems:        1000,
			MaxAgeDays:      30,
			MaxImageCacheMB: 500,
		},
		Files: FilesConfig{
			Sources:  []string{"spotlight"},
			ScanDirs: []string{"~/code"},
		},
		Scripts: ScriptsConfig{
			Dirs: []string{"~/.config/termcast/scripts"},
		},
		Plugins: PluginsConfig{
			Dirs: []string{"~/.config/termcast/plugins"},
		},
		Integrations: IntegrationsConfig{OO: "oo", LO: "lo"},
		Keys:         KeysConfig{ActionPanel: "ctrl+k", Quit: "ctrl+q"},
		Emoji:        EmojiConfig{Aliases: map[string][]string{}},
		Prefixes: PrefixesConfig{
			Apps:      "app",
			Clipboard: "clip",
			Files:     "file",
			Emoji:     "emoji",
			Snippets:  "snip",
			Scripts:   "script",
			System:    "sys",
			LO:        "lo",
			Shell:     ">",
			Pin:       "pin",
		},
		Aliases: map[string][]string{},
		Ranking: RankingConfig{
			Context:      true,
			ContextBoost: 10,
			AliasBoost:   10,
		},
	}
}

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

// Load reads path, or ~/.config/termcast/config.toml when path is empty. A
// missing file is not an error: the defaults are returned.
func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		p, err := paths.ConfigFile()
		if err != nil {
			return cfg, err
		}
		path = p
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("config %s: %w", path, err)
	}
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return cfg, fmt.Errorf("config %s: %w", path, err)
	}
	if err := normalizeAndValidate(&cfg); err != nil {
		return cfg, fmt.Errorf("config %s: %w", path, err)
	}
	return cfg, nil
}

func normalizeAndValidate(cfg *Config) error {
	cfg.Currency.Primary = strings.ToUpper(strings.TrimSpace(cfg.Currency.Primary))
	cfg.Currency.Secondary = strings.ToUpper(strings.TrimSpace(cfg.Currency.Secondary))
	if !currencyCode.MatchString(cfg.Currency.Primary) {
		return fmt.Errorf("currency.primary %q must be a 3-letter code", cfg.Currency.Primary)
	}
	if !currencyCode.MatchString(cfg.Currency.Secondary) {
		return fmt.Errorf("currency.secondary %q must be a 3-letter code", cfg.Currency.Secondary)
	}

	for _, src := range cfg.Files.Sources {
		if src != "spotlight" && src != "scan" {
			return fmt.Errorf("files.sources entry %q must be \"spotlight\" or \"scan\"", src)
		}
	}
	if cfg.Clipboard.MaxItems <= 0 {
		return fmt.Errorf("clipboard.max_items must be > 0")
	}
	if cfg.Clipboard.MaxAgeDays < 0 {
		return fmt.Errorf("clipboard.max_age_days must be >= 0")
	}
	if cfg.Clipboard.MaxImageCacheMB < 0 {
		return fmt.Errorf("clipboard.max_image_cache_mb must be >= 0")
	}
	cfg.Keys.ActionPanel = strings.ToLower(strings.TrimSpace(cfg.Keys.ActionPanel))
	if cfg.Keys.ActionPanel == "" {
		return fmt.Errorf("keys.action_panel must not be empty")
	}
	cfg.Keys.Quit = strings.ToLower(strings.TrimSpace(cfg.Keys.Quit))
	if cfg.Keys.Quit == "" {
		return fmt.Errorf("keys.quit must not be empty")
	}
	if cfg.Emoji.Aliases == nil {
		cfg.Emoji.Aliases = map[string][]string{}
	}
	cfg.Aliases = normalizeAliases(cfg.Aliases)
	if cfg.Ranking.ContextBoost < 0 {
		return fmt.Errorf("ranking.context_boost must be >= 0")
	}
	if cfg.Ranking.AliasBoost < 0 {
		return fmt.Errorf("ranking.alias_boost must be >= 0")
	}
	cfg.Integrations.OO = strings.TrimSpace(cfg.Integrations.OO)
	cfg.Integrations.LO = strings.TrimSpace(cfg.Integrations.LO)

	shellPrefix := strings.ToLower(strings.TrimSpace(cfg.Prefixes.Shell))
	if shellPrefix == "" && cfg.Prefixes.Shell != "" {
		shellPrefix = " "
	}
	cfg.Prefixes = PrefixesConfig{
		Apps:      strings.ToLower(strings.TrimSpace(cfg.Prefixes.Apps)),
		Clipboard: strings.ToLower(strings.TrimSpace(cfg.Prefixes.Clipboard)),
		Files:     strings.ToLower(strings.TrimSpace(cfg.Prefixes.Files)),
		Emoji:     strings.ToLower(strings.TrimSpace(cfg.Prefixes.Emoji)),
		Snippets:  strings.ToLower(strings.TrimSpace(cfg.Prefixes.Snippets)),
		Scripts:   strings.ToLower(strings.TrimSpace(cfg.Prefixes.Scripts)),
		System:    strings.ToLower(strings.TrimSpace(cfg.Prefixes.System)),
		LO:        strings.ToLower(strings.TrimSpace(cfg.Prefixes.LO)),
		Shell:     shellPrefix,
		Pin:       strings.ToLower(strings.TrimSpace(cfg.Prefixes.Pin)),
	}
	seen := map[string]string{}
	for name, prefix := range map[string]string{
		"app": cfg.Prefixes.Apps, "clipboard": cfg.Prefixes.Clipboard,
		"files": cfg.Prefixes.Files, "emoji": cfg.Prefixes.Emoji,
		"snippets": cfg.Prefixes.Snippets, "scripts": cfg.Prefixes.Scripts,
		"system": cfg.Prefixes.System, "lo": cfg.Prefixes.LO,
		"shell": cfg.Prefixes.Shell, "pin": cfg.Prefixes.Pin,
	} {
		if prefix == "" {
			continue
		}
		if other, dup := seen[prefix]; dup {
			return fmt.Errorf("prefixes %s and %s both use %q", other, name, prefix)
		}
		seen[prefix] = name
	}
	return nil
}

func normalizeAliases(raw map[string][]string) map[string][]string {
	out := make(map[string][]string, len(raw))
	seen := make(map[string]map[string]bool, len(raw))
	for key, values := range raw {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if seen[key] == nil {
			seen[key] = map[string]bool{}
		}
		for _, value := range values {
			value = strings.TrimSpace(value)
			if value == "" {
				continue
			}
			lower := strings.ToLower(value)
			if seen[key][lower] {
				continue
			}
			seen[key][lower] = true
			out[key] = append(out[key], value)
		}
	}
	return out
}
