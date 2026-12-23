package syscmd

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode"

	"github.com/0froq/termcast/internal/executil"
)

type call struct {
	name string
	args []string
}

type fakeRunner struct {
	calls   []call
	respond func(name string, args []string) (string, error)
}

func (f *fakeRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cp := append([]string(nil), args...)
	f.calls = append(f.calls, call{name, cp})
	if f.respond != nil {
		out, err := f.respond(name, cp)
		return []byte(out), err
	}
	return nil, nil
}

func hasCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func hasASCII(s string) bool {
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			return true
		}
	}
	return false
}

func TestCatalogShape(t *testing.T) {
	cmds := All()
	wantIDs := []string{
		"lock", "sleep", "darkmode", "empty-trash", "mute", "volume-up", "volume-down",
		"wifi", "bluetooth", "desktop-icons", "restart-finder", "shutdown", "restart",
	}
	if len(cmds) != len(wantIDs) {
		t.Fatalf("All() has %d commands, want %d", len(cmds), len(wantIDs))
	}
	seen := map[string]bool{}
	destructive := map[string]bool{"empty-trash": true, "shutdown": true, "restart": true}
	keepOpen := map[string]bool{
		"darkmode": true, "empty-trash": true, "mute": true, "volume-up": true, "volume-down": true,
		"wifi": true, "bluetooth": true, "desktop-icons": true, "restart-finder": true,
	}
	for i, c := range cmds {
		if c.ID != wantIDs[i] {
			t.Errorf("command %d ID = %q, want %q", i, c.ID, wantIDs[i])
		}
		if seen[c.ID] {
			t.Errorf("duplicate ID %q", c.ID)
		}
		seen[c.ID] = true
		if c.Title == "" || c.Description == "" {
			t.Errorf("%s missing title/description", c.ID)
		}
		if hasCJK(c.Title) || hasCJK(c.Description) {
			t.Errorf("%s display strings must be English: %q / %q", c.ID, c.Title, c.Description)
		}
		if c.Destructive != destructive[c.ID] {
			t.Errorf("%s Destructive = %v, want %v", c.ID, c.Destructive, destructive[c.ID])
		}
		if c.KeepOpen != keepOpen[c.ID] {
			t.Errorf("%s KeepOpen = %v, want %v", c.ID, c.KeepOpen, keepOpen[c.ID])
		}
		if len(c.Steps) == 0 && c.Run == nil {
			t.Errorf("%s has neither steps nor Run", c.ID)
		}
		cjk, ascii := false, false
		for _, k := range c.Keywords {
			cjk = cjk || hasCJK(k)
			ascii = ascii || hasASCII(k)
		}
		if !cjk || !ascii {
			t.Errorf("%s keywords need Chinese and English: %v", c.ID, c.Keywords)
		}
		if got, ok := ByID(c.ID); !ok || got.ID != c.ID {
			t.Errorf("ByID(%q) = %+v, %v", c.ID, got, ok)
		}
	}
	if _, ok := ByID("missing"); ok {
		t.Error("ByID missing reported ok")
	}
}

func TestExecuteStaticStepsAndErrorHint(t *testing.T) {
	f := &fakeRunner{}
	sleep, _ := ByID("sleep")
	if err := sleep.Execute(context.Background(), f); err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 1 || f.calls[0].name != "pmset" || strings.Join(f.calls[0].args, " ") != "sleepnow" {
		t.Errorf("sleep calls = %+v", f.calls)
	}

	fr := &fakeRunner{respond: func(name string, args []string) (string, error) {
		return "", errors.New("not allowed")
	}}
	lock, _ := ByID("lock")
	err := lock.Execute(context.Background(), fr)
	if err == nil || !strings.Contains(err.Error(), "Lock Screen") || !strings.Contains(err.Error(), "Accessibility") {
		t.Errorf("lock error = %v, want title and hint", err)
	}
	if len(fr.calls) != 1 || fr.calls[0].name != "osascript" {
		t.Errorf("lock calls = %+v", fr.calls)
	}
}

func TestToggleDesktopIcons(t *testing.T) {
	write := func(out string, readErr error) *fakeRunner {
		f := &fakeRunner{}
		f.respond = func(name string, args []string) (string, error) {
			switch {
			case name == "defaults" && len(args) > 0 && args[0] == "read":
				return out, readErr
			case name == "defaults" && len(args) > 0 && args[0] == "write":
				return "", nil
			case name == "killall":
				return "", nil
			}
			return "", nil
		}
		return f
	}

	f := write("1\n", nil)
	cmd, _ := ByID("desktop-icons")
	if err := cmd.Execute(context.Background(), f); err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 3 || strings.Join(f.calls[1].args, " ") != "write com.apple.finder CreateDesktop -bool false" || f.calls[2].name != "killall" {
		t.Errorf("desktop icons from 1 calls = %+v", f.calls)
	}

	f = write("0\n", nil)
	if err := cmd.Execute(context.Background(), f); err != nil {
		t.Fatal(err)
	}
	if strings.Join(f.calls[1].args, " ") != "write com.apple.finder CreateDesktop -bool true" {
		t.Errorf("desktop icons from 0 calls = %+v", f.calls)
	}

	f = write("", errors.New("key missing"))
	if err := cmd.Execute(context.Background(), f); err != nil {
		t.Fatal(err)
	}
	if strings.Join(f.calls[1].args, " ") != "write com.apple.finder CreateDesktop -bool false" {
		t.Errorf("desktop icons default calls = %+v", f.calls)
	}
}

func TestToggleWiFiAndBluetooth(t *testing.T) {
	wifi, _ := ByID("wifi")
	listing := "Hardware Port: Ethernet\nDevice: en1\n\nHardware Port: Wi-Fi\nDevice: en0\nEthernet Address: aa:bb\n"
	for _, tc := range []struct {
		power, want string
	}{
		{"Wi-Fi Power (en0): On\n", "off"},
		{"Wi-Fi Power (en0): Off\n", "on"},
	} {
		f := &fakeRunner{}
		f.respond = func(name string, args []string) (string, error) {
			if name == "networksetup" && len(args) > 0 {
				switch args[0] {
				case "-listallhardwareports":
					return listing, nil
				case "-getairportpower":
					return tc.power, nil
				}
			}
			return "", nil
		}
		if err := wifi.Execute(context.Background(), f); err != nil {
			t.Fatalf("wifi power %q: %v", tc.power, err)
		}
		if len(f.calls) != 3 {
			t.Fatalf("wifi calls = %+v", f.calls)
		}
		last := f.calls[2]
		if last.name != "networksetup" || strings.Join(last.args, " ") != "-setairportpower en0 "+tc.want {
			t.Errorf("wifi set call = %+v, want %s", last, tc.want)
		}
	}

	noWifi := &fakeRunner{respond: func(name string, args []string) (string, error) {
		if name == "networksetup" && args[0] == "-listallhardwareports" {
			return "Hardware Port: Ethernet\nDevice: en1\n", nil
		}
		return "", nil
	}}
	if err := wifi.Execute(context.Background(), noWifi); err == nil || !strings.Contains(err.Error(), "Wi-Fi") {
		t.Errorf("wifi no device error = %v", err)
	}

	bt, _ := ByID("bluetooth")
	for _, tc := range []struct{ state, want string }{{"1\n", "0"}, {"0\n", "1"}} {
		f := &fakeRunner{respond: func(name string, args []string) (string, error) {
			if name == "blueutil" && len(args) == 1 && args[0] == "-p" {
				return tc.state, nil
			}
			return "", nil
		}}
		if err := bt.Execute(context.Background(), f); err != nil {
			t.Fatalf("bluetooth %q: %v", tc.state, err)
		}
		if len(f.calls) != 2 || strings.Join(f.calls[1].args, " ") != "-p "+tc.want {
			t.Errorf("bluetooth calls = %+v, want -p %s", f.calls, tc.want)
		}
	}
	missing := &fakeRunner{respond: func(name string, args []string) (string, error) {
		return "", errors.New("executable file not found")
	}}
	if err := bt.Execute(context.Background(), missing); err == nil || !strings.Contains(err.Error(), "blueutil") || !strings.Contains(err.Error(), "brew install") {
		t.Errorf("bluetooth missing error = %v", err)
	}
}

func TestParseWiFiDevice(t *testing.T) {
	cases := map[string]string{
		"Hardware Port: Wi-Fi\nDevice: en0\n":                                         "en0",
		"Hardware Port: Ethernet\nDevice: en1\n\nHardware Port: Wi-Fi\nDevice: en2\n": "en2",
		"Hardware Port: Ethernet\nDevice: en1\n":                                      "",
		"":                                                                            "",
	}
	for in, want := range cases {
		if got := parseWiFiDevice(in); got != want {
			t.Errorf("parseWiFiDevice(%q) = %q, want %q", in, got, want)
		}
	}
	_ = executil.Func(nil)
}
