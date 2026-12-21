package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type ClipboardItem struct {
	ID           int64
	Kind         string
	Text         string
	ImagePath    string
	ImageFormat  string
	Width        int
	Height       int
	ByteSize     int64
	Hash         string
	SourceApp    string
	Pinned       bool
	CreatedAt    time.Time
	LastCopiedAt time.Time
}

type AppRecord struct {
	Path        string
	Name        string
	DisplayName string
	BundleID    string
	Names       []string
	UpdatedAt   time.Time
}

type Rate struct {
	Code      string
	Rate      float64
	FetchedAt time.Time
}

type Usage struct {
	Count      int
	LastUsedAt time.Time
}

const schema = `
CREATE TABLE IF NOT EXISTS clipboard_items (
  id INTEGER PRIMARY KEY,
  kind TEXT NOT NULL,
  text TEXT,
  image_path TEXT,
  image_format TEXT,
  width INTEGER,
  height INTEGER,
  byte_size INTEGER,
  hash TEXT NOT NULL,
  source_app TEXT,
  pinned INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  last_copied_at INTEGER NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_clipboard_items_hash ON clipboard_items(hash);
CREATE INDEX IF NOT EXISTS idx_clipboard_items_last ON clipboard_items(last_copied_at DESC);
CREATE TABLE IF NOT EXISTS app_index (
  path TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  display_name TEXT NOT NULL DEFAULT '',
  bundle_id TEXT NOT NULL DEFAULT '',
  names TEXT NOT NULL DEFAULT '[]',
  updated_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS exchange_rates (
  code TEXT PRIMARY KEY,
  rate REAL NOT NULL,
  fetched_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS usage_stats (
  item_key TEXT PRIMARY KEY,
  count INTEGER NOT NULL DEFAULT 0,
  last_used_at INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS favorites (
  item_key TEXT PRIMARY KEY,
  pinned_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS meta (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);`

func Open(path string) (*Store, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA busy_timeout=5000",
		"PRAGMA foreign_keys=ON",
	} {
		if _, err := db.Exec(pragma); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("sqlite %s: %w", pragma, err)
		}
	}
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) UpsertClipboard(item ClipboardItem) (int64, bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = tx.Rollback() }()

	var id int64
	err = tx.QueryRow(`SELECT id FROM clipboard_items WHERE hash = ?`, item.Hash).Scan(&id)
	if err == nil {
		if _, err := tx.Exec(`UPDATE clipboard_items SET last_copied_at = ? WHERE id = ?`, item.LastCopiedAt.Unix(), id); err != nil {
			return 0, false, err
		}
		if err := tx.Commit(); err != nil {
			return 0, false, err
		}
		return id, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, false, err
	}
	res, err := tx.Exec(`INSERT INTO clipboard_items
		(kind, text, image_path, image_format, width, height, byte_size, hash, source_app, pinned, created_at, last_copied_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.Kind, item.Text, item.ImagePath, item.ImageFormat, item.Width, item.Height, item.ByteSize,
		item.Hash, item.SourceApp, boolInt(item.Pinned), item.CreatedAt.Unix(), item.LastCopiedAt.Unix())
	if err != nil {
		return 0, false, err
	}
	id, err = res.LastInsertId()
	if err != nil {
		return 0, false, err
	}
	if err := tx.Commit(); err != nil {
		return 0, false, err
	}
	return id, true, nil
}

func (s *Store) ListClipboard(kind string, limit int) ([]ClipboardItem, error) {
	if limit <= 0 {
		limit = -1
	}
	query := `SELECT id, kind, COALESCE(text, ''), COALESCE(image_path, ''), COALESCE(image_format, ''),
		COALESCE(width, 0), COALESCE(height, 0), COALESCE(byte_size, 0), hash, COALESCE(source_app, ''),
		pinned, created_at, last_copied_at
		FROM clipboard_items`
	args := []any{}
	if kind != "" && kind != "all" {
		query += ` WHERE kind = ?`
		args = append(args, kind)
	}
	query += ` ORDER BY pinned DESC, last_copied_at DESC, id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []ClipboardItem
	for rows.Next() {
		var it ClipboardItem
		var pinned int
		var created, last int64
		if err := rows.Scan(&it.ID, &it.Kind, &it.Text, &it.ImagePath, &it.ImageFormat,
			&it.Width, &it.Height, &it.ByteSize, &it.Hash, &it.SourceApp,
			&pinned, &created, &last); err != nil {
			return nil, err
		}
		it.Pinned = pinned != 0
		it.CreatedAt = time.Unix(created, 0)
		it.LastCopiedAt = time.Unix(last, 0)
		items = append(items, it)
	}
	return items, rows.Err()
}

func (s *Store) SetClipboardPinned(id int64, pinned bool) error {
	_, err := s.db.Exec(`UPDATE clipboard_items SET pinned = ? WHERE id = ?`, boolInt(pinned), id)
	return err
}

func (s *Store) TouchClipboard(id int64, at time.Time) error {
	_, err := s.db.Exec(`UPDATE clipboard_items SET last_copied_at = ? WHERE id = ?`, at.Unix(), id)
	return err
}

func (s *Store) DeleteClipboard(id int64) (string, error) {
	var imagePath string
	err := s.db.QueryRow(`SELECT COALESCE(image_path, '') FROM clipboard_items WHERE id = ?`, id).Scan(&imagePath)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if _, err := s.db.Exec(`DELETE FROM clipboard_items WHERE id = ?`, id); err != nil {
		return "", err
	}
	return imagePath, nil
}

func (s *Store) ClearClipboard() ([]string, error) {
	rows, err := s.db.Query(`SELECT COALESCE(image_path, '') FROM clipboard_items WHERE COALESCE(image_path, '') != ''`)
	if err != nil {
		return nil, err
	}
	var paths []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			rows.Close()
			return nil, err
		}
		if p != "" {
			paths = append(paths, p)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	if _, err := s.db.Exec(`DELETE FROM clipboard_items`); err != nil {
		return nil, err
	}
	return paths, nil
}

// PruneClipboard removes unpinned items older than maxAgeDays (when > 0), then
// deletes the oldest unpinned items until at most maxItems (when > 0) remain.
// It returns the image paths of deleted rows.
func (s *Store) PruneClipboard(now time.Time, maxItems, maxAgeDays int) ([]string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var removed []string
	if maxAgeDays > 0 {
		cutoff := now.Add(-time.Duration(maxAgeDays) * 24 * time.Hour).Unix()
		rows, err := tx.Query(`SELECT id, COALESCE(image_path, '') FROM clipboard_items WHERE pinned = 0 AND last_copied_at < ?`, cutoff)
		if err != nil {
			return nil, err
		}
		type victim struct {
			id  int64
			img string
		}
		var victims []victim
		for rows.Next() {
			var v victim
			if err := rows.Scan(&v.id, &v.img); err != nil {
				rows.Close()
				return nil, err
			}
			victims = append(victims, v)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
		for _, v := range victims {
			if _, err := tx.Exec(`DELETE FROM clipboard_items WHERE id = ?`, v.id); err != nil {
				return nil, err
			}
			if v.img != "" {
				removed = append(removed, v.img)
			}
		}
	}
	if maxItems > 0 {
		for {
			var count int
			if err := tx.QueryRow(`SELECT COUNT(*) FROM clipboard_items`).Scan(&count); err != nil {
				return nil, err
			}
			if count <= maxItems {
				break
			}
			var id int64
			var img string
			err := tx.QueryRow(`SELECT id, COALESCE(image_path, '') FROM clipboard_items WHERE pinned = 0 ORDER BY last_copied_at ASC, id ASC LIMIT 1`).Scan(&id, &img)
			if errors.Is(err, sql.ErrNoRows) {
				break
			}
			if err != nil {
				return nil, err
			}
			if _, err := tx.Exec(`DELETE FROM clipboard_items WHERE id = ?`, id); err != nil {
				return nil, err
			}
			if img != "" {
				removed = append(removed, img)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return removed, nil
}

// PruneClipboardImages deletes the oldest unpinned image rows until the total
// image byte_size fits within maxBytes. A non-positive maxBytes is a no-op.
func (s *Store) PruneClipboardImages(maxBytes int64) ([]string, error) {
	if maxBytes <= 0 {
		return nil, nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var removed []string
	for {
		var total int64
		if err := tx.QueryRow(`SELECT COALESCE(SUM(byte_size), 0) FROM clipboard_items WHERE kind = 'image'`).Scan(&total); err != nil {
			return nil, err
		}
		if total <= maxBytes {
			break
		}
		var id int64
		var img string
		err := tx.QueryRow(`SELECT id, COALESCE(image_path, '') FROM clipboard_items WHERE kind = 'image' AND pinned = 0 ORDER BY last_copied_at ASC, id ASC LIMIT 1`).Scan(&id, &img)
		if errors.Is(err, sql.ErrNoRows) {
			break
		}
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(`DELETE FROM clipboard_items WHERE id = ?`, id); err != nil {
			return nil, err
		}
		if img != "" {
			removed = append(removed, img)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return removed, nil
}

func (s *Store) SyncApps(records []AppRecord, now time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM app_index`); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO app_index (path, name, display_name, bundle_id, names, updated_at) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, r := range records {
		names := r.Names
		if names == nil {
			names = []string{}
		}
		encoded, err := json.Marshal(names)
		if err != nil {
			return err
		}
		updated := r.UpdatedAt
		if updated.IsZero() {
			updated = now
		}
		if _, err := stmt.Exec(r.Path, r.Name, r.DisplayName, r.BundleID, string(encoded), updated.Unix()); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO meta (key, value) VALUES ('apps_refreshed_at', ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, fmt.Sprint(now.Unix())); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ListApps() ([]AppRecord, error) {
	rows, err := s.db.Query(`SELECT path, name, display_name, bundle_id, names, updated_at FROM app_index ORDER BY path ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var apps []AppRecord
	for rows.Next() {
		var r AppRecord
		var names string
		var updated int64
		if err := rows.Scan(&r.Path, &r.Name, &r.DisplayName, &r.BundleID, &names, &updated); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(names), &r.Names); err != nil {
			r.Names = nil
		}
		r.UpdatedAt = time.Unix(updated, 0)
		apps = append(apps, r)
	}
	return apps, rows.Err()
}

func (s *Store) ReplaceRates(rates map[string]float64, fetchedAt time.Time) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM exchange_rates`); err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO exchange_rates (code, rate, fetched_at) VALUES (?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for code, rate := range rates {
		if _, err := stmt.Exec(code, rate, fetchedAt.Unix()); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListRates() ([]Rate, error) {
	rows, err := s.db.Query(`SELECT code, rate, fetched_at FROM exchange_rates ORDER BY code ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var rates []Rate
	for rows.Next() {
		var r Rate
		var fetched int64
		if err := rows.Scan(&r.Code, &r.Rate, &fetched); err != nil {
			return nil, err
		}
		r.FetchedAt = time.Unix(fetched, 0)
		rates = append(rates, r)
	}
	return rates, rows.Err()
}

func (s *Store) BumpUsage(key string, now time.Time) error {
	_, err := s.db.Exec(`INSERT INTO usage_stats (item_key, count, last_used_at) VALUES (?, 1, ?)
		ON CONFLICT(item_key) DO UPDATE SET count = count + 1, last_used_at = excluded.last_used_at`, key, now.Unix())
	return err
}

func (s *Store) GetUsage() (map[string]Usage, error) {
	rows, err := s.db.Query(`SELECT item_key, count, last_used_at FROM usage_stats`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Usage{}
	for rows.Next() {
		var key string
		var u Usage
		var last int64
		if err := rows.Scan(&key, &u.Count, &last); err != nil {
			return nil, err
		}
		u.LastUsedAt = time.Unix(last, 0)
		out[key] = u
	}
	return out, rows.Err()
}

func (s *Store) SetFavorite(key string, pinned bool, now time.Time) error {
	if key == "" {
		return nil
	}
	if pinned {
		_, err := s.db.Exec(`INSERT INTO favorites (item_key, pinned_at) VALUES (?, ?)
			ON CONFLICT(item_key) DO UPDATE SET pinned_at = excluded.pinned_at`, key, now.Unix())
		return err
	}
	_, err := s.db.Exec(`DELETE FROM favorites WHERE item_key = ?`, key)
	return err
}

func (s *Store) ListFavorites() (map[string]bool, error) {
	rows, err := s.db.Query(`SELECT item_key FROM favorites`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		out[key] = true
	}
	return out, rows.Err()
}

func (s *Store) SetMeta(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO meta (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

func (s *Store) GetMeta(key string) (string, bool, error) {
	var value string
	err := s.db.QueryRow(`SELECT value FROM meta WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return value, true, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
