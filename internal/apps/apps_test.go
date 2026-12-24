package apps

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/0froq/termcast/internal/executil"
	"github.com/0froq/termcast/internal/store"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseInfoPlistStrings(t *testing.T) {
	utf8Body := `/* comment */ "CFBundleDisplayName" = "测试应用";
"CFBundleName" = "测试";
`
	if got := parseInfoPlistStrings([]byte(utf8Body)); len(got) != 2 || got[0] != "测试应用" || got[1] != "测试" {
		t.Errorf("parse utf8 = %v, want [测试应用 测试]", got)
	}

	utf16Body := encodeUTF16LE(utf8Body)
	if got := parseInfoPlistStrings(utf16Body); len(got) != 2 || got[0] != "测试应用" || got[1] != "测试" {
		t.Errorf("parse utf16 = %v, want [测试应用 测试]", got)
	}

	escaped := `"CFBundleDisplayName" = "Say \"Hi\"";`
	if got := parseInfoPlistStrings([]byte(escaped)); len(got) != 1 || got[0] != `Say "Hi"` {
		t.Errorf("parse escaped = %v", got)
	}

	if got := parseInfoPlistStrings([]byte("not a strings file")); len(got) != 0 {
		t.Errorf("parse garbage = %v, want none", got)
	}
}

func encodeUTF16LE(s string) []byte {
	u := utf16.Encode([]rune(s))
	out := []byte{0xFF, 0xFE}
	for _, r := range u {
		var b [2]byte
		binary.LittleEndian.PutUint16(b[:], r)
		out = append(out, b[:]...)
	}
	return out
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func TestScanBundlesAndLocalizations(t *testing.T) {
	root := t.TempDir()
	demo := filepath.Join(root, "Utilities", "Group", "Demo.app")
	write(t, filepath.Join(demo, "Contents", "Info.plist"), `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>CFBundleDisplayName</key><string>Demo App</string>
<key>CFBundleName</key><string>DemoName</string>
<key>CFBundleIdentifier</key><string>com.example.demo</string>
</dict></plist>`)
	write(t, filepath.Join(demo, "Contents", "Resources", "zh-Hans.lproj", "InfoPlist.strings"),
		`"CFBundleDisplayName" = "演示应用";`)
	// A nested .app inside another bundle must not be listed separately.
	write(t, filepath.Join(demo, "Contents", "Helpers", "Inner.app", "Contents", "Info.plist"), `<plist version="1.0"><dict></dict></plist>`)

	other := filepath.Join(root, "Other.app")
	if err := os.MkdirAll(filepath.Join(other, "Contents"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "readme.txt"), "hello")

	apps, err := Scan([]string{root, filepath.Join(root, "missing")})
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 2 {
		t.Fatalf("Scan = %+v, want 2 apps", apps)
	}
	if apps[0].Path >= apps[1].Path {
		t.Errorf("Scan not sorted by path: %s, %s", apps[0].Path, apps[1].Path)
	}
	byName := map[string]App{}
	for _, a := range apps {
		byName[a.Name] = a
	}
	d := byName["Demo"]
	if d.DisplayName != "Demo App" || d.BundleID != "com.example.demo" || d.Path != demo {
		t.Errorf("Demo app = %+v", d)
	}
	for _, want := range []string{"Demo", "Demo App", "DemoName", "com.example.demo", "演示应用"} {
		if !contains(d.Names, want) {
			t.Errorf("Demo.Names = %v, missing %q", d.Names, want)
		}
	}
	if contains(d.Names, "Inner") {
		t.Errorf("Demo.Names included nested app: %v", d.Names)
	}
	o := byName["Other"]
	if o.DisplayName != "Other" || o.BundleID != "" {
		t.Errorf("Other app = %+v", o)
	}
}

func TestSyncCachedAndLoadOrScan(t *testing.T) {
	dir := t.TempDir()
	s, err := store.Open(filepath.Join(dir, "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	t0 := time.Unix(1_700_000_000, 0)
	apps := []App{{Path: "/Applications/A.app", Name: "A", DisplayName: "App A", BundleID: "com.a", Names: []string{"A", "甲"}}}
	if err := SyncStore(s, apps, t0); err != nil {
		t.Fatal(err)
	}
	cached, ok, err := LoadCached(s)
	if err != nil || !ok || len(cached) != 1 || cached[0].DisplayName != "App A" || !contains(cached[0].Names, "甲") {
		t.Errorf("LoadCached = %+v, %v, %v", cached, ok, err)
	}

	called := false
	got, err := LoadOrScan(s, func() ([]App, error) { called = true; return nil, nil })
	if err != nil || called || len(got) != 1 {
		t.Errorf("LoadOrScan with cache = %+v, %v; scanner called=%v", got, err, called)
	}

	s2, err := store.Open(filepath.Join(dir, "b.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	fakeApps := []App{{Path: "/Applications/B.app", Name: "B", DisplayName: "App B", BundleID: "com.b", Names: []string{"B"}}}
	called = false
	got, err = LoadOrScan(s2, func() ([]App, error) { called = true; return fakeApps, nil })
	if err != nil || !called || len(got) != 1 || got[0].Name != "B" {
		t.Errorf("LoadOrScan empty = %+v, %v; called=%v", got, err, called)
	}
	cached, ok, err = LoadCached(s2)
	if err != nil || !ok || len(cached) != 1 || cached[0].Name != "B" {
		t.Errorf("cache after scan = %+v, %v, %v", cached, ok, err)
	}

	got, err = LoadOrScan(nil, func() ([]App, error) { return fakeApps, nil })
	if err != nil || len(got) != 1 {
		t.Errorf("LoadOrScan nil store = %+v, %v", got, err)
	}
}

func TestRunningParseAndIsRunning(t *testing.T) {
	data := `[{"pid":10,"bundle_id":"com.example.demo","name":"Demo","path":"/Applications/Demo.app"},{"pid":11,"bundle_id":"","name":"Other","path":"/Applications/Other.app"}]`
	running, err := parseRunningApps([]byte(data))
	if err != nil || len(running) != 2 {
		t.Fatalf("parseRunningApps = %+v, %v", running, err)
	}
	if running[0].PID != 10 || running[0].BundleID != "com.example.demo" || running[0].Path != "/Applications/Demo.app" {
		t.Errorf("running[0] = %+v", running[0])
	}
	if !IsRunning(App{BundleID: "com.example.demo", Path: "/elsewhere/Demo.app"}, running) {
		t.Error("IsRunning should match by bundle id")
	}
	if !IsRunning(App{Path: "/Applications/Other.app"}, running) {
		t.Error("IsRunning should match by path")
	}
	if IsRunning(App{BundleID: "com.nope", Path: "/Applications/Nope.app"}, running) {
		t.Error("IsRunning matched unknown app")
	}
	if got, err := parseRunningApps(nil); err != nil || len(got) != 0 {
		t.Errorf("parse empty = %v, %v", got, err)
	}
	if _, err := parseRunningApps([]byte("not json")); err == nil {
		t.Error("parse bad json: expected error")
	}
}

func TestOpenAndRevealActions(t *testing.T) {
	type call struct {
		name string
		args []string
	}
	var calls []call
	r := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		calls = append(calls, call{name, append([]string(nil), args...)})
		return nil, nil
	})
	app := App{Path: "/Applications/Demo.app"}
	if err := Open(context.Background(), app, r); err != nil {
		t.Fatal(err)
	}
	if err := Reveal(context.Background(), app, r); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[0].name != "open" || strings.Join(calls[0].args, " ") != "/Applications/Demo.app" {
		t.Errorf("open call = %+v", calls)
	}
	if calls[1].name != "open" || strings.Join(calls[1].args, " ") != "-R /Applications/Demo.app" {
		t.Errorf("reveal call = %+v", calls[1])
	}
	if got := strings.Join(OpenFileWithArgs("/Applications/Code.app", "/tmp/a.txt"), " "); got != "-a /Applications/Code.app /tmp/a.txt" {
		t.Errorf("OpenFileWithArgs = %q", got)
	}
}

func TestOpenRexShowsMainSessionBeforeFallback(t *testing.T) {
	var calls []struct {
		name string
		args []string
	}
	r := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		calls = append(calls, struct {
			name string
			args []string
		}{name, append([]string(nil), args...)})
		if name == "osascript" {
			return []byte("shown\n"), nil
		}
		return nil, nil
	})
	app := App{Path: "/Applications/Rex.app", BundleID: "com.superlogical.rex"}
	if err := Open(context.Background(), app, r); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0].name != "osascript" {
		t.Fatalf("Open(Rex) calls = %+v, want only osascript", calls)
	}
	script := strings.Join(calls[0].args, " ")
	if !strings.Contains(script, "quick-terminal") || !strings.Contains(script, "show ") {
		t.Errorf("Rex script = %q, want main session selection and show", script)
	}
}

func TestOpenRexFallsBackToOpenWhenNoMainSession(t *testing.T) {
	var names []string
	r := executil.Func(func(ctx context.Context, name string, args ...string) ([]byte, error) {
		names = append(names, name)
		if name == "osascript" {
			return []byte("missing\n"), nil
		}
		return nil, nil
	})
	app := App{Path: "/Applications/Rex.app", BundleID: "com.superlogical.rex"}
	if err := Open(context.Background(), app, r); err != nil {
		t.Fatal(err)
	}
	if strings.Join(names, ",") != "osascript,open" {
		t.Fatalf("Open(Rex) calls = %v, want osascript then open", names)
	}
}

func TestScanIncludesSymlinkedSystemApps(t *testing.T) {
	targetRoot := t.TempDir()
	target := filepath.Join(targetRoot, "Safari.app")
	write(t, filepath.Join(target, "Contents", "Info.plist"), `<plist version="1.0"><dict>
<key>CFBundleDisplayName</key><string>Safari</string>
<key>CFBundleIdentifier</key><string>com.apple.Safari</string>
</dict></plist>`)
	root := t.TempDir()
	link := filepath.Join(root, "Safari.app")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	apps, err := Scan([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 1 || apps[0].Path != link || apps[0].DisplayName != "Safari" || apps[0].BundleID != "com.apple.Safari" {
		t.Fatalf("Scan symlinked app = %+v, want Safari at %s", apps, link)
	}
}

func TestScanSkipsHiddenDirectories(t *testing.T) {
	root := t.TempDir()
	good := filepath.Join(root, "Good.app")
	write(t, filepath.Join(good, "Contents", "Info.plist"), `<plist version="1.0"><dict>
<key>CFBundleDisplayName</key><string>Good</string>
</dict></plist>`)
	hidden := filepath.Join(root, ".WorkBuddy AI.app.installing.5.9.4.42593613", "Contents", "Frameworks", "Repair.app")
	write(t, filepath.Join(hidden, "Contents", "Info.plist"), `<plist version="1.0"><dict>
<key>CFBundleDisplayName</key><string>RepairApp</string>
</dict></plist>`)

	apps, err := Scan([]string{root})
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 1 || apps[0].Path != good {
		t.Fatalf("Scan = %+v, want only %s", apps, good)
	}
}

func TestLoadCachedHidesHelpersAndHiddenBundles(t *testing.T) {
	dir := t.TempDir()
	s, err := store.Open(filepath.Join(dir, "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	records := []App{
		{Path: "/Applications/Demo.app", Name: "Demo", DisplayName: "Demo", BundleID: "com.example.demo", Names: []string{"Demo"}},
		{Path: "/Applications/.WorkBuddy AI.app.installing.5.9.4.42593613/Contents/Frameworks/Repair.app", Name: "Repair", DisplayName: "RepairApp"},
		{Path: "/Applications/Demo.app/Contents/Frameworks/Demo Helper.app", Name: "Demo Helper", DisplayName: "Demo Helper"},
	}
	if err := SyncStore(s, records, time.Unix(1_700_000_000, 0)); err != nil {
		t.Fatal(err)
	}
	cached, ok, err := LoadCached(s)
	if err != nil || !ok {
		t.Fatalf("LoadCached = %+v, %v, %v", cached, ok, err)
	}
	if len(cached) != 1 || cached[0].Path != "/Applications/Demo.app" {
		t.Fatalf("LoadCached = %+v, want only Demo.app", cached)
	}
}
