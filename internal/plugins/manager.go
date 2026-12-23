package plugins

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

type pendingResult struct {
	resp Response
	err  error
}

type client struct {
	manifest Manifest
	cwd      string
	spawn    spawnFunc

	mu      sync.Mutex
	writeMu sync.Mutex
	conn    conn
	pending map[string]chan pendingResult
	seq     int
	closed  bool
}

// Options configures a Manager.
type Options struct {
	Cwd string
}

// Manager owns one persistent process per enabled plugin and multiplexes
// JSON Lines requests by request ID.
type Manager struct {
	cwd     string
	spawn   spawnFunc
	order   []Manifest
	byID    map[string]Manifest
	mu      sync.Mutex
	clients map[string]*client
	closed  bool
}

// NewManager creates a manager for enabled manifests. Processes start lazily
// on the first request.
func NewManager(manifests []Manifest, opts Options) *Manager {
	active := Active(manifests)
	m := &Manager{
		cwd:     opts.Cwd,
		spawn:   startProcess,
		byID:    make(map[string]Manifest, len(active)),
		clients: map[string]*client{},
	}
	for _, manifest := range active {
		if _, exists := m.byID[manifest.ID]; exists {
			continue
		}
		m.byID[manifest.ID] = manifest
		m.order = append(m.order, manifest)
	}
	sort.Slice(m.order, func(i, j int) bool {
		if m.order[i].Name != m.order[j].Name {
			return m.order[i].Name < m.order[j].Name
		}
		return m.order[i].ID < m.order[j].ID
	})
	return m
}

// Manifests returns the enabled plugin manifests in display order.
func (m *Manager) Manifests() []Manifest {
	return append([]Manifest(nil), m.order...)
}

// Manifest looks up an enabled plugin manifest by ID.
func (m *Manager) Manifest(id string) (Manifest, bool) {
	manifest, ok := m.byID[id]
	return manifest, ok
}

func (m *Manager) clientFor(id string) (*client, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, fmt.Errorf("plugin manager is closed")
	}
	manifest, ok := m.byID[id]
	if !ok {
		return nil, fmt.Errorf("unknown plugin %q", id)
	}
	if c, ok := m.clients[id]; ok {
		return c, nil
	}
	c := &client{
		manifest: manifest,
		cwd:      m.cwd,
		spawn:    m.spawn,
	}
	m.clients[id] = c
	return c, nil
}

// Query asks one plugin for candidates matching query.
func (m *Manager) Query(ctx context.Context, pluginID, query string) ([]Item, error) {
	c, err := m.clientFor(pluginID)
	if err != nil {
		return nil, err
	}
	resp, err := c.request(ctx, Request{Type: RequestQuery, Query: query, Cwd: m.cwd})
	if err != nil {
		return nil, err
	}
	return resp.Items, nil
}

// Preview asks one plugin to enrich an item with preview text and/or an image.
func (m *Manager) Preview(ctx context.Context, pluginID, itemID string) (PreviewResult, error) {
	c, err := m.clientFor(pluginID)
	if err != nil {
		return PreviewResult{}, err
	}
	resp, err := c.request(ctx, Request{Type: RequestPreview, ItemID: itemID})
	if err != nil {
		return PreviewResult{}, err
	}
	return PreviewResult{
		Preview: resp.Preview,
		Image:   NormalizeImagePath(resp.Image),
	}, nil
}

// Invoke runs one plugin action with optional named parameters.
func (m *Manager) Invoke(ctx context.Context, pluginID, itemID, actionID string, params map[string]string) (InvokeResult, error) {
	c, err := m.clientFor(pluginID)
	if err != nil {
		return InvokeResult{}, err
	}
	resp, err := c.request(ctx, Request{
		Type:   RequestInvoke,
		ItemID: itemID,
		Action: actionID,
		Params: params,
	})
	if err != nil {
		return InvokeResult{}, err
	}
	return InvokeResult{
		OK:      resp.OK,
		Output:  resp.Output,
		Message: resp.Message,
		Display: resp.Display,
		Error:   resp.Error,
	}, nil
}

// Close stops every running plugin process.
func (m *Manager) Close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	clients := make([]*client, 0, len(m.clients))
	for _, c := range m.clients {
		clients = append(clients, c)
	}
	m.mu.Unlock()
	for _, c := range clients {
		c.close()
	}
}

func (c *client) close() {
	c.mu.Lock()
	c.closed = true
	conn := c.conn
	c.conn = nil
	pending := c.pending
	c.pending = nil
	c.mu.Unlock()
	if conn != nil {
		_ = conn.close()
	}
	err := fmt.Errorf("plugin %s: client closed", c.manifest.Name)
	for _, ch := range pending {
		ch <- pendingResult{err: err}
	}
}

func (c *client) ensureStartedLocked() error {
	if c.conn != nil {
		return nil
	}
	if c.closed {
		return fmt.Errorf("client closed")
	}
	conn, err := c.spawn(c.manifest, c.cwd)
	if err != nil {
		return err
	}
	c.conn = conn
	if c.pending == nil {
		c.pending = map[string]chan pendingResult{}
	}
	go c.readLoop(conn)
	return nil
}

func (c *client) readLoop(conn conn) {
	for {
		line, err := conn.readLine()
		if err != nil {
			c.failConnection(conn, fmt.Errorf("connection closed: %w", err))
			return
		}
		if strings.TrimSpace(string(line)) == "" {
			continue
		}
		resp, err := ParseResponse(line)
		if err != nil {
			c.failConnection(conn, fmt.Errorf("protocol error: %w", err))
			return
		}
		c.dispatch(resp)
	}
}

func (c *client) dispatch(resp Response) {
	c.mu.Lock()
	ch := c.pending[resp.ID]
	if ch != nil {
		delete(c.pending, resp.ID)
	}
	c.mu.Unlock()
	if ch != nil {
		ch <- pendingResult{resp: resp}
	}
}

func (c *client) failConnection(conn conn, err error) {
	c.mu.Lock()
	var chans []chan pendingResult
	if c.conn == conn {
		c.conn = nil
		for id, ch := range c.pending {
			chans = append(chans, ch)
			delete(c.pending, id)
		}
	}
	c.mu.Unlock()
	_ = conn.close()
	wrapped := fmt.Errorf("plugin %s: %w", c.manifest.Name, err)
	for _, ch := range chans {
		ch <- pendingResult{err: wrapped}
	}
}

func (c *client) removePending(id string) {
	c.mu.Lock()
	delete(c.pending, id)
	c.mu.Unlock()
}

func (c *client) request(ctx context.Context, req Request) (Response, error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return Response{}, fmt.Errorf("plugin %s: client closed", c.manifest.Name)
	}
	if err := c.ensureStartedLocked(); err != nil {
		c.mu.Unlock()
		return Response{}, fmt.Errorf("plugin %s: %w", c.manifest.Name, err)
	}
	c.seq++
	req.ID = fmt.Sprintf("%s-%d", req.Type, c.seq)
	req.Protocol = ProtocolVersion
	line, err := EncodeRequest(req)
	if err != nil {
		c.mu.Unlock()
		return Response{}, fmt.Errorf("plugin %s: %w", c.manifest.Name, err)
	}
	ch := make(chan pendingResult, 1)
	c.pending[req.ID] = ch
	conn := c.conn
	timeout := time.Duration(c.manifest.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = DefaultTimeoutMS * time.Millisecond
	}
	c.mu.Unlock()

	c.writeMu.Lock()
	err = conn.writeLine(line)
	c.writeMu.Unlock()
	if err != nil {
		c.removePending(req.ID)
		c.failConnection(conn, fmt.Errorf("write request: %w", err))
		return Response{}, fmt.Errorf("plugin %s: %w", c.manifest.Name, err)
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case res := <-ch:
		if res.err != nil {
			return Response{}, res.err
		}
		if err := res.resp.ValidateFor(req.Type); err != nil {
			wrapped := fmt.Errorf("protocol error: %w", err)
			c.failConnection(conn, wrapped)
			return Response{}, fmt.Errorf("plugin %s: %w", c.manifest.Name, wrapped)
		}
		if res.resp.Type == ResponseError {
			return Response{}, fmt.Errorf("plugin %s: %s", c.manifest.Name, res.resp.Error)
		}
		return res.resp, nil
	case <-ctx.Done():
		c.removePending(req.ID)
		return Response{}, fmt.Errorf("plugin %s: %w", c.manifest.Name, ctx.Err())
	case <-timer.C:
		c.removePending(req.ID)
		return Response{}, fmt.Errorf("plugin %s: %s request timed out after %s", c.manifest.Name, req.Type, timeout)
	}
}
