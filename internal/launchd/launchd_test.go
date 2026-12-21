package launchd

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"howett.net/plist"

	"github.com/0froq/termcast/internal/executil"
)

func TestPlistXML(t *testing.T) {
	xml := PlistXML("/usr/local/bin/termcast", "/Users/me/Library/Logs/termcast/daemon.log")
	var m map[string]any
	if _, err := plist.Unmarshal([]byte(xml), &m); err != nil {
		t.Fatalf("PlistXML is not a valid plist: %v\n%s", err, xml)
	}
	if m["Label"] != "com.0froq.termcast" {
		t.Errorf("Label = %v", m["Label"])
	}
	args, _ := m["ProgramArguments"].([]any)
	if len(args) != 2 || args[0] != "/usr/local/bin/termcast" || args[1] != "daemon" {
		t.Errorf("ProgramArguments = %v", args)
	}
	if m["RunAtLoad"] != true || m["KeepAlive"] != true {
		t.Errorf("RunAtLoad/KeepAlive = %v/%v", m["RunAtLoad"], m["KeepAlive"])
	}
	if m["StandardOutPath"] != "/Users/me/Library/Logs/termcast/daemon.log" || m["StandardErrorPath"] != "/Users/me/Library/Logs/termcast/daemon.log" {
		t.Errorf("log paths = %v / %v", m["StandardOutPath"], m["StandardErrorPath"])
	}

	escaped := PlistXML(`/tmp/a&b`, `/tmp/l<og`)
	var m2 map[string]any
	if _, err := plist.Unmarshal([]byte(escaped), &m2); err != nil {
		t.Fatalf("escaped PlistXML invalid: %v", err)
	}
	args2, _ := m2["ProgramArguments"].([]any)
	if len(args2) != 2 || args2[0] != `/tmp/a&b` || m2["StandardOutPath"] != `/tmp/l<og` {
		t.Errorf("escaped paths did not round-trip: args=%v log=%v", args2, m2["StandardOutPath"])
	}
}

type call struct {
	name string
	args []string
}

type fakeRunner struct {
	calls   []call
	respond func(name string, args []string) ([]byte, error)
}

func (f *fakeRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, call{name, append([]string(nil), args...)})
	if f.respond != nil {
		return f.respond(name, args)
	}
	return nil, nil
}

func TestInstallUninstallStatus(t *testing.T) {
	dir := t.TempDir()
	plistPath := filepath.Join(dir, "LaunchAgents", "com.0froq.termcast.plist")
	logPath := filepath.Join(dir, "Logs", "termcast", "daemon.log")
	execPath := "/usr/local/bin/termcast"
	fr := &fakeRunner{respond: func(name string, args []string) ([]byte, error) {
		if len(args) > 0 && args[0] == "print" {
			return nil, errors.New("not loaded")
		}
		return nil, nil
	}}
	mgr := New(Options{
		PlistPath: plistPath, LogPath: logPath, ExecPath: execPath, Runner: fr, UID: 501,
	})

	st, err := mgr.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.Installed || st.Loaded || st.PlistPath != plistPath {
		t.Errorf("status before install = %+v", st)
	}
	if len(fr.calls) != 1 || strings.Join(fr.calls[0].args, " ") != "print gui/501/com.0froq.termcast" {
		t.Errorf("status print calls = %+v", fr.calls)
	}

	fr.calls = nil
	if err := mgr.Install(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(fr.calls) != 2 {
		t.Fatalf("install calls = %+v", fr.calls)
	}
	if strings.Join(fr.calls[0].args, " ") != "bootout gui/501/com.0froq.termcast" ||
		strings.Join(fr.calls[1].args, " ") != "bootstrap gui/501 "+plistPath {
		t.Errorf("install calls = %+v", fr.calls)
	}
	data, err := os.ReadFile(plistPath)
	if err != nil || string(data) != PlistXML(execPath, logPath) {
		t.Errorf("plist content = %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Dir(logPath)); err != nil {
		t.Errorf("log dir was not created: %v", err)
	}

	// Loaded status when launchctl print succeeds.
	fr.calls = nil
	fr.respond = func(name string, args []string) ([]byte, error) { return []byte("details"), nil }
	st, err = mgr.Status(context.Background())
	if err != nil || !st.Installed || !st.Loaded {
		t.Errorf("status loaded = %+v, %v", st, err)
	}

	fr.calls = nil
	fr.respond = func(name string, args []string) ([]byte, error) { return nil, nil }
	if err := mgr.Uninstall(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(fr.calls) != 1 || strings.Join(fr.calls[0].args, " ") != "bootout gui/501/com.0froq.termcast" {
		t.Errorf("uninstall calls = %+v", fr.calls)
	}
	if _, err := os.Stat(plistPath); !os.IsNotExist(err) {
		t.Errorf("plist should be removed, stat err = %v", err)
	}
	// Uninstalling again is not an error.
	if err := mgr.Uninstall(context.Background()); err != nil {
		t.Errorf("second uninstall = %v", err)
	}
}

func TestInstallBootstrapFailureKeepsPlist(t *testing.T) {
	dir := t.TempDir()
	plistPath := filepath.Join(dir, "com.0froq.termcast.plist")
	fr := &fakeRunner{respond: func(name string, args []string) ([]byte, error) {
		if len(args) > 0 && args[0] == "bootstrap" {
			return nil, errors.New("bootstrap failed")
		}
		return nil, nil
	}}
	mgr := New(Options{
		PlistPath: plistPath, LogPath: filepath.Join(dir, "daemon.log"),
		ExecPath: "/bin/termcast", Runner: fr, UID: 501,
	})
	if err := mgr.Install(context.Background()); err == nil {
		t.Fatal("Install with failing bootstrap should error")
	}
	if _, err := os.Stat(plistPath); err != nil {
		t.Errorf("plist should remain after bootstrap failure: %v", err)
	}
	_ = executil.OS
}
