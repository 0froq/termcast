package apps

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf16"

	"howett.net/plist"

	"github.com/0froq/termcast/internal/executil"
	"github.com/0froq/termcast/internal/paths"
	"github.com/0froq/termcast/internal/rex"
	"github.com/0froq/termcast/internal/store"
)

// App is one .app bundle found by the scanner.
type App struct {
	Path        string
	Name        string   // bundle filename without .app
	DisplayName string   // CFBundleDisplayName / CFBundleName / filename
	BundleID    string   // CFBundleIdentifier
	Names       []string // every searchable name: filename, display, bundle name, bundle id, zh localizations
}

// RunningApp is one running application from NSWorkspace.
type RunningApp struct {
	PID      int
	BundleID string
	Name     string
	Path     string
}

// DefaultRoots are the directories scanned for application bundles.
var DefaultRoots = []string{"/Applications", "~/Applications", "/System/Applications"}

// Scan walks roots recursively for .app bundles and reads their Info.plist
// and Chinese localization strings. Missing roots are skipped.
func Scan(roots []string) ([]App, error) {
	seen := map[string]bool{}
	var out []App
	for _, root := range roots {
		expanded, err := paths.Expand(root)
		if err != nil {
			continue
		}
		info, err := os.Stat(expanded)
		if err != nil || !info.IsDir() {
			continue
		}
		_ = filepath.WalkDir(expanded, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || d == nil {
				return nil
			}
			if !d.IsDir() {
				if d.Type()&fs.ModeSymlink != 0 && strings.HasSuffix(strings.ToLower(d.Name()), ".app") {
					if info, err := os.Stat(path); err == nil && info.IsDir() && allowAppPath(path) && !seen[path] {
						seen[path] = true
						out = append(out, appFromBundle(path))
					}
				}
				return nil
			}
			if path == expanded {
				return nil
			}
			if strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			if strings.HasSuffix(strings.ToLower(d.Name()), ".app") {
				if allowAppPath(path) && !seen[path] {
					seen[path] = true
					out = append(out, appFromBundle(path))
				}
				return filepath.SkipDir
			}
			return nil
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// ScanDefault scans DefaultRoots.
func ScanDefault() ([]App, error) {
	return Scan(DefaultRoots)
}

func appFromBundle(bundlePath string) App {
	base := filepath.Base(bundlePath)
	name := base
	if strings.HasSuffix(strings.ToLower(name), ".app") {
		name = name[:len(name)-4]
	}
	display, bundleName, bundleID := parseInfoPlist(filepath.Join(bundlePath, "Contents", "Info.plist"))
	if display == "" {
		display = name
	}
	parts := []string{name, display, bundleName, bundleID}
	resourcesDir := filepath.Join(bundlePath, "Contents", "Resources")
	if entries, err := os.ReadDir(resourcesDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			lower := strings.ToLower(e.Name())
			if !strings.HasPrefix(lower, "zh") || !strings.HasSuffix(lower, ".lproj") {
				continue
			}
			data, err := os.ReadFile(filepath.Join(resourcesDir, e.Name(), "InfoPlist.strings"))
			if err != nil {
				continue
			}
			parts = append(parts, parseInfoPlistStrings(data)...)
		}
	}
	return App{
		Path:        bundlePath,
		Name:        name,
		DisplayName: display,
		BundleID:    bundleID,
		Names:       uniqueNonEmpty(parts...),
	}
}

func parseInfoPlist(path string) (display, name, bundleID string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", ""
	}
	var m map[string]any
	if _, err := plist.Unmarshal(data, &m); err != nil {
		return "", "", ""
	}
	get := func(key string) string {
		if v, ok := m[key].(string); ok {
			return strings.TrimSpace(v)
		}
		return ""
	}
	return get("CFBundleDisplayName"), get("CFBundleName"), get("CFBundleIdentifier")
}

var localizationEntry = regexp.MustCompile(`(?m)"?(CFBundleDisplayName|CFBundleName)"?\s*=\s*"((?:[^"\\]|\\.)*)"\s*;`)

// parseInfoPlistStrings extracts CFBundleDisplayName / CFBundleName from an
// InfoPlist.strings file (UTF-8 or UTF-16, or a plist).
func parseInfoPlistStrings(data []byte) []string {
	trimmed := bytes.TrimSpace(data)
	if bytes.HasPrefix(trimmed, []byte("bplist")) || bytes.HasPrefix(trimmed, []byte("<?xml")) {
		var m map[string]any
		if _, err := plist.Unmarshal(data, &m); err == nil {
			var out []string
			for _, key := range []string{"CFBundleDisplayName", "CFBundleName"} {
				if v, ok := m[key].(string); ok && strings.TrimSpace(v) != "" {
					out = append(out, strings.TrimSpace(v))
				}
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	text := decodeText(data)
	matches := localizationEntry.FindAllStringSubmatch(text, -1)
	var out []string
	for _, m := range matches {
		if v := strings.TrimSpace(unescapeQuoted(m[2])); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func decodeText(data []byte) string {
	if len(data) >= 2 {
		if data[0] == 0xFF && data[1] == 0xFE {
			return decodeUTF16(data[2:], binary.LittleEndian)
		}
		if data[0] == 0xFE && data[1] == 0xFF {
			return decodeUTF16(data[2:], binary.BigEndian)
		}
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	return string(data)
}

func decodeUTF16(data []byte, order binary.ByteOrder) string {
	if len(data)%2 != 0 {
		data = data[:len(data)-1]
	}
	units := make([]uint16, 0, len(data)/2)
	for i := 0; i+1 < len(data); i += 2 {
		units = append(units, order.Uint16(data[i:i+2]))
	}
	return string(utf16.Decode(units))
}

var escapeReplacer = strings.NewReplacer(`\"`, `"`, `\\`, `\`, `\n`, "\n", `\t`, "\t")

func unescapeQuoted(s string) string { return escapeReplacer.Replace(s) }

// allowAppPath hides updates staging folders, hidden helpers and nested app
// bundles that are not launchable applications.
func allowAppPath(path string) bool {
	clean := filepath.Clean(path)
	parts := strings.Split(clean, string(filepath.Separator))
	for i, part := range parts {
		if part == "" || part == "." || part == ".." {
			continue
		}
		if strings.HasPrefix(part, ".") {
			return false
		}
		if i < len(parts)-1 && strings.HasSuffix(strings.ToLower(part), ".app") {
			return false
		}
	}
	return true
}

func uniqueNonEmpty(parts ...string) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	return out
}

// SyncStore replaces the app index cache with apps.
func SyncStore(s *store.Store, apps []App, now time.Time) error {
	if s == nil {
		return nil
	}
	records := make([]store.AppRecord, 0, len(apps))
	for _, a := range apps {
		records = append(records, store.AppRecord{
			Path:        a.Path,
			Name:        a.Name,
			DisplayName: a.DisplayName,
			BundleID:    a.BundleID,
			Names:       append([]string(nil), a.Names...),
			UpdatedAt:   now,
		})
	}
	return s.SyncApps(records, now)
}

// FromRecords converts cached records back to App values.
func FromRecords(records []store.AppRecord) []App {
	out := make([]App, 0, len(records))
	for _, r := range records {
		out = append(out, App{
			Path:        r.Path,
			Name:        r.Name,
			DisplayName: r.DisplayName,
			BundleID:    r.BundleID,
			Names:       append([]string(nil), r.Names...),
		})
	}
	return out
}

// LoadCached returns the cached app index. found is false when the cache is
// empty or s is nil.
func LoadCached(s *store.Store) (apps []App, found bool, err error) {
	if s == nil {
		return nil, false, nil
	}
	records, err := s.ListApps()
	if err != nil {
		return nil, false, err
	}
	filtered := make([]store.AppRecord, 0, len(records))
	for _, r := range records {
		if allowAppPath(r.Path) {
			filtered = append(filtered, r)
		}
	}
	if len(filtered) == 0 {
		return nil, false, nil
	}
	return FromRecords(filtered), true, nil
}

// LoadOrScan uses the cached app index, otherwise scans once with scan and
// best-effort writes the cache back.
func LoadOrScan(s *store.Store, scan func() ([]App, error)) ([]App, error) {
	if cached, ok, err := LoadCached(s); err != nil {
		return nil, err
	} else if ok {
		return cached, nil
	}
	apps, err := scan()
	if err != nil {
		return nil, err
	}
	if s != nil {
		_ = SyncStore(s, apps, time.Now())
	}
	return apps, nil
}

// Open opens an app bundle through `open`. Rex is shown through its scripting
// API first so launching it from its Quick Terminal raises the main window.
func Open(ctx context.Context, app App, r executil.Runner) error {
	if app.BundleID == rex.BundleID && rex.ShowMainWindow(ctx, r) {
		return nil
	}
	_, err := r.Run(ctx, "open", app.Path)
	return err
}

// Reveal reveals an app in Finder.
func Reveal(ctx context.Context, app App, r executil.Runner) error {
	_, err := r.Run(ctx, "open", "-R", app.Path)
	return err
}

// OpenFileWithArgs returns the `open` arguments to open filePath with the app
// at appPath.
func OpenFileWithArgs(appPath, filePath string) []string {
	return []string{"-a", appPath, filePath}
}

// IsRunning reports whether app matches a running application by bundle id or
// path.
func IsRunning(app App, running []RunningApp) bool {
	for _, r := range running {
		if app.BundleID != "" && r.BundleID != "" && app.BundleID == r.BundleID {
			return true
		}
		if app.Path != "" && r.Path != "" && samePath(app.Path, r.Path) {
			return true
		}
	}
	return false
}

func samePath(a, b string) bool {
	if filepath.Clean(a) == filepath.Clean(b) {
		return true
	}
	ea, errA := filepath.EvalSymlinks(a)
	eb, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && ea == eb
}

func parseRunningApps(data []byte) ([]RunningApp, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}
	var raw []struct {
		PID      int    `json:"pid"`
		BundleID string `json:"bundle_id"`
		Name     string `json:"name"`
		Path     string `json:"path"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	out := make([]RunningApp, 0, len(raw))
	for _, r := range raw {
		out = append(out, RunningApp{PID: r.PID, BundleID: r.BundleID, Name: r.Name, Path: r.Path})
	}
	return out, nil
}
