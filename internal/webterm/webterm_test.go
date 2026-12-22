package webterm

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestShellInvocation(t *testing.T) {
	args, err := shellInvocation("/bin/zsh", "/Applications/My App/termcast", "/tmp/work dir", "/tmp/my config.toml")
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 4 || args[0] != "-l" || args[1] != "-i" || args[2] != "-c" {
		t.Fatalf("args = %#v", args)
	}
	for _, want := range []string{
		`exec env TERM_PROGRAM=iTerm.app '/Applications/My App/termcast'`,
		`--cwd '/tmp/work dir'`,
		`--config '/tmp/my config.toml'`,
	} {
		if !strings.Contains(args[3], want) {
			t.Errorf("command %q missing %q", args[3], want)
		}
	}

	fish, err := shellInvocation("/opt/homebrew/bin/fish", "/bin/termcast", "/tmp/work", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(fish) != 4 || !strings.Contains(fish[3], "exec env TERM_PROGRAM=iTerm.app '/bin/termcast' --cwd '/tmp/work'") {
		t.Errorf("fish args = %#v", fish)
	}
}

func TestChildEnv(t *testing.T) {
	env := childEnv([]string{
		"HOME=/tmp/home",
		"TERM=old",
		"COLORTERM=old",
		"TMUX=/tmp/tmux,1,0",
		"TMUX_PANE=%1",
		"TERM_PROGRAM=ghostty",
		"KITTY_WINDOW_ID=1",
		"GHOSTTY_QUICK_TERMINAL=1",
		"REX_BLOCK=block:x",
		"REX_BIN_DIR=/tmp/rex",
	})
	got := map[string]string{}
	for _, item := range env {
		k, v, _ := strings.Cut(item, "=")
		got[k] = v
	}
	if got["HOME"] != "/tmp/home" {
		t.Errorf("HOME = %q", got["HOME"])
	}
	if got["TERM"] != "xterm-256color" || got["COLORTERM"] != "truecolor" {
		t.Errorf("terminal env = %#v", got)
	}
	for _, key := range []string{"TMUX", "TMUX_PANE", "TERM_PROGRAM", "KITTY_WINDOW_ID", "GHOSTTY_QUICK_TERMINAL", "REX_BLOCK", "REX_BIN_DIR"} {
		if _, ok := got[key]; ok {
			t.Errorf("%s should be removed from child env", key)
		}
	}
}

func TestServerAuthAssetsAndSession(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "fake-termcast")
	script := "#!/bin/sh\nprintf 'ARGS:%s\\n' \"$*\"\nprintf 'READY\\n'\nexec /bin/cat\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	srv, err := New(Options{
		Cwd:        dir,
		Executable: fake,
		Shell:      "/bin/sh",
		NoOpen:     true,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx) }()

	pageURL := srv.URL()
	parsed, err := url.Parse(pageURL)
	if err != nil {
		t.Fatal(err)
	}
	token := parsed.Query().Get("token")
	if len(token) < 32 {
		t.Fatalf("token = %q", token)
	}
	origin := parsed.Scheme + "://" + parsed.Host

	resp, err := http.Get(pageURL)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `id="terminal"`) {
		t.Fatalf("index = %d %q", resp.StatusCode, body)
	}
	if !strings.Contains(resp.Header.Get("Content-Security-Policy"), "'wasm-unsafe-eval'") {
		t.Errorf("CSP missing wasm-unsafe-eval: %q", resp.Header.Get("Content-Security-Policy"))
	}
	if resp, err := http.Get(origin + "/?token=wrong"); err != nil || resp.StatusCode != http.StatusForbidden {
		t.Errorf("wrong token status = %v, err = %v", resp.StatusCode, err)
		if resp != nil {
			resp.Body.Close()
		}
	}
	for _, asset := range []string{"/assets/xterm.js", "/assets/addon-image.js"} {
		resp, err = http.Get(origin + asset)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s status = %d", asset, resp.StatusCode)
		}
		if asset == "/assets/addon-image.js" && !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/javascript") {
			t.Errorf("addon-image content type = %q", resp.Header.Get("Content-Type"))
		}
	}

	wsURL := "ws://" + parsed.Host + "/ws?token=" + url.QueryEscape(token)
	conn, resp, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		t.Fatalf("dial: %v (status %d)", err, status)
	}
	conn.SetReadDeadline(time.Now().Add(4 * time.Second))

	var output strings.Builder
	readUntil := func(want string) {
		t.Helper()
		for !strings.Contains(output.String(), want) {
			mt, data, err := conn.ReadMessage()
			if err != nil {
				t.Fatalf("read waiting for %q: %v (got %q)", want, err, output.String())
			}
			if mt == websocket.BinaryMessage {
				output.Write(data)
			}
		}
	}
	readUntil("ARGS:--cwd " + dir)
	readUntil("READY")

	if err := conn.WriteMessage(websocket.BinaryMessage, []byte("hello\n")); err != nil {
		t.Fatal(err)
	}
	readUntil("hello")
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"resize","cols":100,"rows":30}`)); err != nil {
		t.Fatal(err)
	}
	conn.Close()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Serve = %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("Serve did not return after websocket closed")
	}
}

func TestRunOpensBrowser(t *testing.T) {
	opened := make(chan string, 1)
	var gotURL string
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		errCh <- Run(ctx, Options{
			Shell:      "/bin/sh",
			Executable: "/bin/true",
			OnURL:      func(u string) { gotURL = u },
			OpenURL: func(u string) error {
				opened <- u
				return nil
			},
		})
	}()
	select {
	case u := <-opened:
		if !strings.Contains(u, "http://127.0.0.1:") || !strings.Contains(u, "token=") {
			t.Fatalf("opened URL = %q", u)
		}
		if gotURL != u {
			t.Fatalf("OnURL = %q, opened = %q", gotURL, u)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("browser was not opened")
	}
	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Run = %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
}

func TestSameOrigin(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4321/ws", nil)
	if !sameOrigin(req) {
		t.Error("missing origin should be allowed for non-browser clients")
	}
	req.Header.Set("Origin", "http://127.0.0.1:4321")
	if !sameOrigin(req) {
		t.Error("same origin should be allowed")
	}
	req.Header.Set("Origin", "http://evil.example")
	if sameOrigin(req) {
		t.Error("cross origin should be rejected")
	}
}
