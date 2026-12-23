package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeConn struct {
	requests  chan Request
	responses chan []byte
	closed    chan struct{}
	closeOnce sync.Once
}

func newFakeConn() *fakeConn {
	return &fakeConn{
		requests:  make(chan Request, 16),
		responses: make(chan []byte, 16),
		closed:    make(chan struct{}),
	}
}

func (f *fakeConn) writeLine(line []byte) error {
	var req Request
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(line))), &req); err != nil {
		return err
	}
	select {
	case f.requests <- req:
		return nil
	case <-f.closed:
		return io.ErrClosedPipe
	}
}

func (f *fakeConn) readLine() ([]byte, error) {
	select {
	case line := <-f.responses:
		return line, nil
	case <-f.closed:
		return nil, io.EOF
	}
}

func (f *fakeConn) close() error {
	f.closeOnce.Do(func() { close(f.closed) })
	return nil
}

func testManifest(timeoutMS int) Manifest {
	return Manifest{
		ID:        "demo",
		Name:      "Demo",
		Mode:      ModeRoot,
		Enabled:   true,
		TimeoutMS: timeoutMS,
	}
}

func newTestManager(t *testing.T, manifests []Manifest) (*Manager, chan *fakeConn) {
	t.Helper()
	mgr := NewManager(manifests, Options{Cwd: "/work"})
	spawns := make(chan *fakeConn, 8)
	mgr.spawn = func(m Manifest, cwd string) (conn, error) {
		c := newFakeConn()
		spawns <- c
		return c, nil
	}
	t.Cleanup(mgr.Close)
	return mgr, spawns
}

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for test channel")
		var zero T
		return zero
	}
}

func noReceive[T any](t *testing.T, ch <-chan T) {
	t.Helper()
	select {
	case v := <-ch:
		t.Fatalf("unexpected value received: %+v", v)
	case <-time.After(40 * time.Millisecond):
	}
}

func responseLine(t *testing.T, id, typ string, fields map[string]any) []byte {
	t.Helper()
	payload := map[string]any{"id": id, "type": typ}
	for key, value := range fields {
		payload[key] = value
	}
	line, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return append(line, '\n')
}

type queryOutcome struct {
	items []Item
	err   error
}

func runQuery(mgr *Manager, ctx context.Context, pluginID, query string) <-chan queryOutcome {
	out := make(chan queryOutcome, 1)
	go func() {
		items, err := mgr.Query(ctx, pluginID, query)
		out <- queryOutcome{items: items, err: err}
	}()
	return out
}

func TestManagerQueryReusesPersistentProcess(t *testing.T) {
	mgr, spawns := newTestManager(t, []Manifest{testManifest(500)})

	out := runQuery(mgr, context.Background(), "demo", "first")
	f := receive(t, spawns)
	req := receive(t, f.requests)
	if req.Type != RequestQuery || req.Query != "first" || req.Protocol != ProtocolVersion || req.Cwd != "/work" || req.ID == "" {
		t.Fatalf("first request = %+v", req)
	}
	f.responses <- responseLine(t, req.ID, ResponseResults, map[string]any{
		"items": []Item{{ID: "a", Title: "Alpha"}},
	})
	res := receive(t, out)
	if res.err != nil || len(res.items) != 1 || res.items[0].Title != "Alpha" {
		t.Fatalf("first query = %+v", res)
	}

	out = runQuery(mgr, context.Background(), "demo", "second")
	req2 := receive(t, f.requests)
	if req2.ID == req.ID || req2.Query != "second" {
		t.Fatalf("second request = %+v", req2)
	}
	f.responses <- responseLine(t, req2.ID, ResponseResults, map[string]any{"items": []Item{}})
	res = receive(t, out)
	if res.err != nil || len(res.items) != 0 {
		t.Fatalf("second query = %+v", res)
	}
	noReceive(t, spawns)
}

func TestManagerPreviewAndInvoke(t *testing.T) {
	mgr, spawns := newTestManager(t, []Manifest{testManifest(500)})

	previewCh := make(chan PreviewResult, 1)
	previewErr := make(chan error, 1)
	go func() {
		p, err := mgr.Preview(context.Background(), "demo", "item-1")
		previewCh <- p
		previewErr <- err
	}()
	f := receive(t, spawns)
	req := receive(t, f.requests)
	if req.Type != RequestPreview || req.ItemID != "item-1" {
		t.Fatalf("preview request = %+v", req)
	}
	f.responses <- responseLine(t, req.ID, ResponsePreview, map[string]any{
		"preview": "Detail text",
		"image":   "/tmp/pic.png",
	})
	if err := receive(t, previewErr); err != nil {
		t.Fatal(err)
	}
	preview := receive(t, previewCh)
	if preview.Preview != "Detail text" || preview.Image != "/tmp/pic.png" {
		t.Fatalf("preview = %+v", preview)
	}

	invokeCh := make(chan InvokeResult, 1)
	invokeErr := make(chan error, 1)
	go func() {
		res, err := mgr.Invoke(context.Background(), "demo", "item-1", "send", map[string]string{"name": "Ada"})
		invokeCh <- res
		invokeErr <- err
	}()
	req = receive(t, f.requests)
	if req.Type != RequestInvoke || req.ItemID != "item-1" || req.Action != "send" || req.Params["name"] != "Ada" {
		t.Fatalf("invoke request = %+v", req)
	}
	f.responses <- responseLine(t, req.ID, ResponseResult, map[string]any{
		"ok": true, "output": "sent", "message": "Done", "display": "inline",
	})
	if err := receive(t, invokeErr); err != nil {
		t.Fatal(err)
	}
	res := receive(t, invokeCh)
	if !res.OK || res.Output != "sent" || res.Message != "Done" || res.Display != "inline" {
		t.Fatalf("invoke result = %+v", res)
	}
}

func TestManagerCancelsStaleQueryAndIgnoresLateResponse(t *testing.T) {
	mgr, spawns := newTestManager(t, []Manifest{testManifest(500)})

	ctx, cancel := context.WithCancel(context.Background())
	out := runQuery(mgr, ctx, "demo", "old")
	f := receive(t, spawns)
	oldReq := receive(t, f.requests)
	cancel()
	res := receive(t, out)
	if !errors.Is(res.err, context.Canceled) {
		t.Fatalf("canceled query err = %v, want context.Canceled", res.err)
	}
	// A late response for the canceled request is dropped by the reader.
	f.responses <- responseLine(t, oldReq.ID, ResponseResults, map[string]any{"items": []Item{{ID: "stale", Title: "Stale"}}})

	out = runQuery(mgr, context.Background(), "demo", "new")
	req := receive(t, f.requests)
	if req.ID == oldReq.ID || req.Query != "new" {
		t.Fatalf("new request = %+v", req)
	}
	f.responses <- responseLine(t, req.ID, ResponseResults, map[string]any{"items": []Item{{ID: "fresh", Title: "Fresh"}}})
	res = receive(t, out)
	if res.err != nil || len(res.items) != 1 || res.items[0].ID != "fresh" {
		t.Fatalf("new query = %+v", res)
	}
	noReceive(t, spawns)
}

func TestManagerTimeoutKeepsProcessForNextRequest(t *testing.T) {
	mgr, spawns := newTestManager(t, []Manifest{testManifest(100)})

	out := runQuery(mgr, context.Background(), "demo", "slow")
	f := receive(t, spawns)
	oldReq := receive(t, f.requests)
	res := receive(t, out)
	if res.err == nil || !strings.Contains(res.err.Error(), "timed out") || !strings.Contains(res.err.Error(), "Demo") {
		t.Fatalf("timeout err = %v", res.err)
	}
	f.responses <- responseLine(t, oldReq.ID, ResponseResults, map[string]any{"items": []Item{}})

	out = runQuery(mgr, context.Background(), "demo", "next")
	req := receive(t, f.requests)
	if req.ID == oldReq.ID {
		t.Fatalf("request id reused: %+v", req)
	}
	f.responses <- responseLine(t, req.ID, ResponseResults, map[string]any{"items": []Item{{ID: "ok", Title: "OK"}}})
	res = receive(t, out)
	if res.err != nil || len(res.items) != 1 || res.items[0].ID != "ok" {
		t.Fatalf("query after timeout = %+v", res)
	}
	noReceive(t, spawns)
}

func TestManagerPluginErrorResponseIsIsolated(t *testing.T) {
	mgr, spawns := newTestManager(t, []Manifest{testManifest(500)})

	out := runQuery(mgr, context.Background(), "demo", "bad")
	f := receive(t, spawns)
	req := receive(t, f.requests)
	f.responses <- responseLine(t, req.ID, ResponseError, map[string]any{"error": "boom"})
	res := receive(t, out)
	if res.err == nil || !strings.Contains(res.err.Error(), "Demo") || !strings.Contains(res.err.Error(), "boom") {
		t.Fatalf("plugin error = %v", res.err)
	}

	out = runQuery(mgr, context.Background(), "demo", "good")
	req = receive(t, f.requests)
	f.responses <- responseLine(t, req.ID, ResponseResults, map[string]any{"items": []Item{{ID: "a", Title: "A"}}})
	res = receive(t, out)
	if res.err != nil || len(res.items) != 1 {
		t.Fatalf("query after plugin error = %+v", res)
	}
	noReceive(t, spawns)
}

func TestManagerMalformedResponseRestartsProcess(t *testing.T) {
	mgr, spawns := newTestManager(t, []Manifest{testManifest(500)})

	out := runQuery(mgr, context.Background(), "demo", "bad")
	f0 := receive(t, spawns)
	_ = receive(t, f0.requests)
	f0.responses <- []byte("{broken\n")
	res := receive(t, out)
	if res.err == nil || !strings.Contains(res.err.Error(), "protocol error") {
		t.Fatalf("malformed response err = %v", res.err)
	}
	select {
	case <-f0.closed:
	default:
		t.Error("malformed process was not closed")
	}

	out = runQuery(mgr, context.Background(), "demo", "retry")
	f1 := receive(t, spawns)
	req2 := receive(t, f1.requests)
	f1.responses <- responseLine(t, req2.ID, ResponseResults, map[string]any{"items": []Item{{ID: "a", Title: "A"}}})
	res = receive(t, out)
	if res.err != nil || len(res.items) != 1 {
		t.Fatalf("query after restart = %+v", res)
	}
}

func TestManagerCrashIsIsolatedAndRestarts(t *testing.T) {
	mgr, spawns := newTestManager(t, []Manifest{testManifest(500)})

	out := runQuery(mgr, context.Background(), "demo", "crash")
	f0 := receive(t, spawns)
	_ = receive(t, f0.requests)
	_ = f0.close()
	res := receive(t, out)
	if res.err == nil || !strings.Contains(res.err.Error(), "connection closed") {
		t.Fatalf("crash err = %v", res.err)
	}

	out = runQuery(mgr, context.Background(), "demo", "recover")
	f1 := receive(t, spawns)
	req := receive(t, f1.requests)
	f1.responses <- responseLine(t, req.ID, ResponseResults, map[string]any{"items": []Item{{ID: "a", Title: "A"}}})
	res = receive(t, out)
	if res.err != nil || len(res.items) != 1 {
		t.Fatalf("query after crash = %+v", res)
	}
}

func TestManagerRejectsUnknownAndDisabledPlugins(t *testing.T) {
	off := testManifest(500)
	off.ID = "off"
	off.Name = "Off"
	off.Enabled = false
	mgr, spawns := newTestManager(t, []Manifest{testManifest(500), off})
	if got := mgr.Manifests(); len(got) != 1 || got[0].ID != "demo" {
		t.Fatalf("Manifests = %+v, want only demo", got)
	}
	if _, ok := mgr.Manifest("off"); ok {
		t.Error("disabled plugin should not be accessible")
	}
	if _, err := mgr.Query(context.Background(), "missing", "x"); err == nil || !strings.Contains(err.Error(), "unknown plugin") {
		t.Errorf("unknown plugin err = %v", err)
	}
	if _, err := mgr.Query(context.Background(), "off", "x"); err == nil || !strings.Contains(err.Error(), "unknown plugin") {
		t.Errorf("disabled plugin err = %v", err)
	}
	noReceive(t, spawns)
}

func TestManagerCloseFailsPendingAndStopsRequests(t *testing.T) {
	mgr, spawns := newTestManager(t, []Manifest{testManifest(500)})
	out := runQuery(mgr, context.Background(), "demo", "pending")
	f := receive(t, spawns)
	_ = receive(t, f.requests)
	mgr.Close()
	res := receive(t, out)
	if res.err == nil || !strings.Contains(res.err.Error(), "closed") {
		t.Fatalf("pending after close err = %v", res.err)
	}
	if _, err := mgr.Query(context.Background(), "demo", "after"); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("query after close err = %v", err)
	}
}
