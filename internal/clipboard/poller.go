package clipboard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/0froq/termcast/internal/store"
)

// PollerOptions configures the clipboard poller.
type PollerOptions struct {
	Store           *store.Store
	Pasteboard      Pasteboard
	ImagesDir       string
	IgnoreApps      []string
	MaxItems        int
	MaxAgeDays      int
	MaxImageCacheMB int
	Now             func() time.Time
}

// Poller polls the pasteboard changeCount and persists new items.
type Poller struct {
	opts            PollerOptions
	initialized     bool
	lastChangeCount int64
}

func NewPoller(opts PollerOptions) *Poller {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Pasteboard == nil {
		opts.Pasteboard = Default()
	}
	return &Poller{opts: opts}
}

// PollOnce records the current clipboard when the changeCount changed since
// the previous poll. The first call always initializes and inspects the
// current clipboard.
func (p *Poller) PollOnce(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	snap, err := p.opts.Pasteboard.Snapshot()
	if err != nil {
		return err
	}
	if p.initialized && snap.ChangeCount == p.lastChangeCount {
		return nil
	}
	p.initialized = true
	p.lastChangeCount = snap.ChangeCount
	if ShouldIgnore(snap, p.opts.IgnoreApps) {
		return nil
	}
	if snap.HasText {
		text, err := p.opts.Pasteboard.ReadText()
		if err != nil {
			return err
		}
		if text != "" {
			return p.recordText(text, snap)
		}
	}
	if snap.HasImage {
		data, width, height, err := p.opts.Pasteboard.ReadImagePNG()
		if err != nil {
			return err
		}
		if len(data) > 0 {
			return p.recordImage(data, width, height, snap)
		}
	}
	return nil
}

// RecordNow reads the current clipboard even when the changeCount is
// unchanged ("立即记录当前剪贴板" socket command).
func (p *Poller) RecordNow(ctx context.Context) error {
	p.initialized = false
	return p.PollOnce(ctx)
}

func (p *Poller) recordText(text string, snap Snapshot) error {
	sum := sha256.Sum256([]byte(text))
	now := p.opts.Now()
	_, _, err := p.opts.Store.UpsertClipboard(store.ClipboardItem{
		Kind:         "text",
		Text:         text,
		Hash:         hex.EncodeToString(sum[:]),
		SourceApp:    snap.SourceApp,
		CreatedAt:    now,
		LastCopiedAt: now,
	})
	if err != nil {
		return err
	}
	return p.prune(now)
}

func (p *Poller) recordImage(data []byte, width, height int, snap Snapshot) error {
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	dir := p.opts.ImagesDir
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, hash+".png")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	now := p.opts.Now()
	_, _, err := p.opts.Store.UpsertClipboard(store.ClipboardItem{
		Kind:         "image",
		ImagePath:    path,
		ImageFormat:  "png",
		Width:        width,
		Height:       height,
		ByteSize:     int64(len(data)),
		Hash:         hash,
		SourceApp:    snap.SourceApp,
		CreatedAt:    now,
		LastCopiedAt: now,
	})
	if err != nil {
		return err
	}
	return p.prune(now)
}

func (p *Poller) prune(now time.Time) error {
	removed, err := p.opts.Store.PruneClipboard(now, p.opts.MaxItems, p.opts.MaxAgeDays)
	if err != nil {
		return err
	}
	maxBytes := int64(p.opts.MaxImageCacheMB) * 1024 * 1024
	removedImages, err := p.opts.Store.PruneClipboardImages(maxBytes)
	if err != nil {
		return err
	}
	for _, path := range append(removed, removedImages...) {
		if path == "" {
			continue
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}
