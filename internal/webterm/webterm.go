// Package webterm serves a loopback-only browser terminal that runs termcast
// inside the user's login shell configuration.
package webterm

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/creack/pty"
	"github.com/gorilla/websocket"
)

//go:embed assets/*
var embeddedAssets embed.FS

var indexHTML = mustAsset("assets/index.html")

// Options configures a local web terminal session.
type Options struct {
	Cwd         string
	ConfigPath  string
	Executable  string
	Shell       string
	Env         []string
	NoOpen      bool
	OnURL       func(string)
	OpenURL     func(string) error
	OnOpenError func(error)
}

// Server runs one local web terminal session.
type Server struct {
	opts      Options
	cwd       string
	shell     string
	shellArgs []string
	token     string
	listener  net.Listener
	http      *http.Server
	url       string

	mu        sync.Mutex
	started   bool
	conn      *websocket.Conn
	ptmx      *os.File
	cmd       *exec.Cmd
	writeMu   sync.Mutex
	done      chan struct{}
	doneOnce  sync.Once
	closeOnce sync.Once
}

// New creates a loopback-only web terminal server and starts listening.
func New(opts Options) (*Server, error) {
	cwd := opts.Cwd
	if cwd == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		cwd = wd
	}
	if abs, err := filepath.Abs(cwd); err == nil {
		cwd = abs
	}
	return newServer(opts, cwd)
}

// Run starts the server, reports the URL, opens the browser when enabled, and
// serves until the session ends or ctx is cancelled.
func Run(ctx context.Context, opts Options) error {
	srv, err := New(opts)
	if err != nil {
		return err
	}
	defer srv.Close()

	if opts.OnURL != nil {
		opts.OnURL(srv.URL())
	}
	if !opts.NoOpen {
		open := opts.OpenURL
		if open == nil {
			open = openInBrowser
		}
		if err := open(srv.URL()); err != nil {
			if opts.OnOpenError != nil {
				opts.OnOpenError(err)
			} else {
				return err
			}
		}
	}
	return srv.Serve(ctx)
}

// URL returns the tokenized page URL.
func (s *Server) URL() string {
	return s.url
}

// Close stops the server and any active session.
func (s *Server) Close() error {
	s.closeOnce.Do(func() {
		s.closeActive()
		if s.http != nil {
			_ = s.http.Close()
		}
		if s.listener != nil {
			_ = s.listener.Close()
		}
	})
	return nil
}

// Serve serves the page and terminal session until it ends or ctx is cancelled.
func (s *Server) Serve(ctx context.Context) error {
	served := make(chan error, 1)
	go func() {
		err := s.http.Serve(s.listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		served <- err
	}()

	select {
	case <-ctx.Done():
		s.closeActive()
		_ = s.http.Close()
		select {
		case <-served:
		case <-time.After(time.Second):
		}
		return nil
	case <-s.done:
		_ = s.http.Close()
		select {
		case err := <-served:
			return err
		case <-time.After(time.Second):
			return nil
		}
	case err := <-served:
		s.closeActive()
		return err
	}
}

func mustAsset(name string) []byte {
	data, err := embeddedAssets.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return data
}

func (s *Server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/ws", s.handleWS)
	mux.HandleFunc("/assets/addon-image.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		http.ServeContent(w, r, "addon-image.js", time.Time{}, bytes.NewReader(mustAsset("assets/addon-image.embed")))
	})
	sub, err := fs.Sub(embeddedAssets, "assets")
	if err == nil {
		mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(sub))))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self' ws: wss:; img-src 'self' blob:; style-src 'self' 'unsafe-inline'; script-src 'self' 'wasm-unsafe-eval'")
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) tokenOK(got string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) == 1
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if !s.tokenOK(r.URL.Query().Get("token")) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(indexHTML))
}

func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	return err == nil && strings.EqualFold(parsed.Host, r.Host)
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.tokenOK(r.URL.Query().Get("token")) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if !s.beginSession() {
		http.Error(w, "session already active", http.StatusConflict)
		return
	}
	upgrader := websocket.Upgrader{
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
		CheckOrigin:     sameOrigin,
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.releaseStart()
		return
	}
	defer s.finishSession()
	defer func() { _ = conn.Close() }()

	s.setActive(conn, nil, nil)
	// nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command -- shell is restricted to supported shells and arguments are quoted
	cmd := exec.Command(s.shell, s.shellArgs...)
	cmd.Dir = s.cwd
	cmd.Env = childEnv(s.opts.Env)
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: 80, Rows: 24})
	if err != nil {
		_ = s.writeJSON(conn, map[string]any{"type": "error", "message": err.Error()})
		return
	}
	s.setActive(conn, ptmx, cmd)

	outDone := make(chan struct{})
	go func() {
		defer close(outDone)
		buf := make([]byte, 32*1024)
		for {
			n, err := ptmx.Read(buf)
			if n > 0 {
				if writeErr := s.writeMessage(conn, websocket.BinaryMessage, buf[:n]); writeErr != nil {
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()

	exitCh := make(chan int, 1)
	go func() {
		err := cmd.Wait()
		code := 0
		if err != nil {
			if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
				code = exitErr.ExitCode()
			} else {
				code = 1
			}
		}
		exitCh <- code
	}()

	exitDone := make(chan struct{})
	go func() {
		defer close(exitDone)
		code := <-exitCh
		<-outDone
		_ = s.writeJSON(conn, map[string]any{"type": "exit", "code": code})
		_ = conn.Close()
	}()

	defer func() {
		s.clearActive()
		_ = conn.Close()
		_ = ptmx.Close()
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		select {
		case <-exitDone:
		case <-time.After(2 * time.Second):
		}
	}()

	for {
		mt, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		switch mt {
		case websocket.BinaryMessage:
			if len(data) > 0 {
				_, _ = ptmx.Write(data)
			}
		case websocket.TextMessage:
			applyResize(ptmx, data)
		}
	}
}

func (s *Server) beginSession() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started {
		return false
	}
	s.started = true
	return true
}

func (s *Server) releaseStart() {
	s.mu.Lock()
	s.started = false
	s.mu.Unlock()
}

func (s *Server) finishSession() {
	s.doneOnce.Do(func() { close(s.done) })
}

func (s *Server) setActive(conn *websocket.Conn, ptmx *os.File, cmd *exec.Cmd) {
	s.mu.Lock()
	s.conn, s.ptmx, s.cmd = conn, ptmx, cmd
	s.mu.Unlock()
}

func (s *Server) clearActive() {
	s.mu.Lock()
	s.conn, s.ptmx, s.cmd = nil, nil, nil
	s.mu.Unlock()
}

func (s *Server) closeActive() {
	s.mu.Lock()
	conn, ptmx, cmd := s.conn, s.ptmx, s.cmd
	s.mu.Unlock()
	if conn != nil {
		_ = conn.Close()
	}
	if ptmx != nil {
		_ = ptmx.Close()
	}
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func (s *Server) writeMessage(conn *websocket.Conn, mt int, data []byte) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return conn.WriteMessage(mt, data)
}

func (s *Server) writeJSON(conn *websocket.Conn, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return s.writeMessage(conn, websocket.TextMessage, data)
}

func applyResize(ptmx *os.File, data []byte) {
	var message struct {
		Type string `json:"type"`
		Cols int    `json:"cols"`
		Rows int    `json:"rows"`
	}
	if json.Unmarshal(data, &message) != nil || message.Type != "resize" {
		return
	}
	if message.Cols < 2 || message.Rows < 1 || message.Cols > 1000 || message.Rows > 1000 {
		return
	}
	_ = pty.Setsize(ptmx, &pty.Winsize{Cols: uint16(message.Cols), Rows: uint16(message.Rows)})
}

func newServer(opts Options, cwd string) (*Server, error) {
	exe := opts.Executable
	if exe == "" {
		var err error
		exe, err = os.Executable()
		if err != nil {
			return nil, err
		}
	}
	if abs, err := filepath.Abs(exe); err == nil {
		exe = abs
	}
	shell := opts.Shell
	if shell == "" {
		shell = os.Getenv("SHELL")
	}
	if shell == "" {
		shell = "/bin/zsh"
	}
	shellArgs, err := shellInvocation(shell, exe, cwd, opts.ConfigPath)
	if err != nil {
		return nil, err
	}
	if opts.Env == nil {
		opts.Env = os.Environ()
	}
	token, err := randomToken()
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &Server{
		opts:      opts,
		cwd:       cwd,
		shell:     shell,
		shellArgs: shellArgs,
		token:     token,
		listener:  listener,
		url:       "http://" + listener.Addr().String() + "/?token=" + url.QueryEscape(token),
		done:      make(chan struct{}),
	}
	s.http = &http.Server{
		Handler:           s.handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	return s, nil
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func openInBrowser(u string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", u)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	return cmd.Start()
}
