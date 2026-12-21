package store

import (
	"path/filepath"
	"reflect"
	"sort"
	"testing"
	"time"
)

func openTest(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "nested", "termcast.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestClipboardDedupeAndQueries(t *testing.T) {
	s := openTest(t)
	t0 := time.Unix(1_700_000_000, 0)
	id1, inserted, err := s.UpsertClipboard(ClipboardItem{Kind: "text", Text: "hello", Hash: "h1", SourceApp: "Safari", CreatedAt: t0, LastCopiedAt: t0})
	if err != nil || !inserted || id1 == 0 {
		t.Fatalf("first upsert = %d, %v, %v", id1, inserted, err)
	}
	t1 := t0.Add(time.Minute)
	id2, inserted, err := s.UpsertClipboard(ClipboardItem{Kind: "text", Text: "hello", Hash: "h1", SourceApp: "Safari", CreatedAt: t1, LastCopiedAt: t1})
	if err != nil || inserted || id2 != id1 {
		t.Fatalf("duplicate upsert = %d, %v, %v; want id %d not inserted", id2, inserted, err, id1)
	}
	items, err := s.ListClipboard("", 10)
	if err != nil || len(items) != 1 {
		t.Fatalf("ListClipboard = %v, %v", items, err)
	}
	if !items[0].CreatedAt.Equal(t0) || !items[0].LastCopiedAt.Equal(t1) {
		t.Errorf("times = %v / %v, want created %v last %v", items[0].CreatedAt, items[0].LastCopiedAt, t0, t1)
	}

	imgID, _, err := s.UpsertClipboard(ClipboardItem{Kind: "image", ImagePath: "/img/a.png", ImageFormat: "png", Width: 10, Height: 20, ByteSize: 123, Hash: "h2", CreatedAt: t0, LastCopiedAt: t0})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = s.UpsertClipboard(ClipboardItem{Kind: "text", Text: "pinned", Hash: "h3", Pinned: true, CreatedAt: t0.Add(-time.Hour), LastCopiedAt: t0.Add(-time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	texts, _ := s.ListClipboard("text", 10)
	if len(texts) != 2 || texts[0].Text != "pinned" {
		t.Errorf("text list = %+v, want pinned first", texts)
	}
	images, _ := s.ListClipboard("image", 10)
	if len(images) != 1 || images[0].ID != imgID {
		t.Errorf("image list = %+v", images)
	}
	all, _ := s.ListClipboard("", 10)
	if len(all) != 3 || all[0].Text != "pinned" {
		t.Errorf("all list order = %+v", all)
	}

	if err := s.SetClipboardPinned(imgID, true); err != nil {
		t.Fatal(err)
	}
	images, _ = s.ListClipboard("image", 10)
	if !images[0].Pinned {
		t.Error("pinned not persisted")
	}
	if err := s.TouchClipboard(imgID, t1.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	images, _ = s.ListClipboard("image", 10)
	if !images[0].LastCopiedAt.Equal(t1.Add(time.Minute)) {
		t.Errorf("touched last = %v", images[0].LastCopiedAt)
	}
	path, err := s.DeleteClipboard(imgID)
	if err != nil || path != "/img/a.png" {
		t.Errorf("DeleteClipboard = %q, %v", path, err)
	}
	images, _ = s.ListClipboard("image", 10)
	if len(images) != 0 {
		t.Errorf("image list after delete = %+v", images)
	}
	paths, err := s.ClearClipboard()
	if err != nil || len(paths) != 0 {
		t.Errorf("ClearClipboard empty store paths = %v, %v", paths, err)
	}
	all, _ = s.ListClipboard("", 10)
	if len(all) != 0 {
		t.Errorf("list after clear = %+v", all)
	}
}

func TestPruneClipboardAgeAndCount(t *testing.T) {
	s := openTest(t)
	t0 := time.Unix(1_700_000_000, 0)
	add := func(hash, kind, image string, at time.Time, pinned bool) {
		t.Helper()
		if _, _, err := s.UpsertClipboard(ClipboardItem{Kind: kind, Text: "t-" + hash, ImagePath: image, Hash: hash, Pinned: pinned, CreatedAt: at, LastCopiedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	add("old", "image", "/img/old.png", t0.Add(-40*24*time.Hour), false)
	add("oldpin", "image", "/img/oldpin.png", t0.Add(-50*24*time.Hour), true)
	add("mid", "image", "/img/mid.png", t0.Add(-20*24*time.Hour), false)
	add("new", "image", "/img/new.png", t0.Add(-1*24*time.Hour), false)

	removed, err := s.PruneClipboard(t0, 100, 30)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(removed, []string{"/img/old.png"}) {
		t.Errorf("age prune removed %v, want [/img/old.png]", removed)
	}
	items, _ := s.ListClipboard("", 100)
	if len(items) != 3 {
		t.Fatalf("remaining = %d, want 3", len(items))
	}

	removed, err = s.PruneClipboard(t0, 2, 30)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(removed, []string{"/img/mid.png"}) {
		t.Errorf("count prune removed %v, want [/img/mid.png]", removed)
	}
	removed, err = s.PruneClipboard(t0, 1, 30)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(removed, []string{"/img/new.png"}) {
		t.Errorf("count prune to 1 removed %v, want [/img/new.png] (pinned kept)", removed)
	}
	items, _ = s.ListClipboard("", 100)
	if len(items) != 1 || !items[0].Pinned {
		t.Errorf("final items = %+v, want only pinned", items)
	}
}

func TestPruneClipboardImagesCacheLimit(t *testing.T) {
	s := openTest(t)
	t0 := time.Unix(1_700_000_000, 0)
	add := func(hash, image string, size int64, at time.Time, pinned bool) {
		t.Helper()
		if _, _, err := s.UpsertClipboard(ClipboardItem{Kind: "image", ImagePath: image, ByteSize: size, Hash: hash, Pinned: pinned, CreatedAt: at, LastCopiedAt: at}); err != nil {
			t.Fatal(err)
		}
	}
	add("old", "/img/old.png", 400, t0.Add(-3*24*time.Hour), false)
	add("pin", "/img/pin.png", 400, t0.Add(-5*24*time.Hour), true)
	add("new", "/img/new.png", 400, t0.Add(-1*24*time.Hour), false)

	removed, err := s.PruneClipboardImages(800)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(removed, []string{"/img/old.png"}) {
		t.Errorf("image prune removed %v, want [/img/old.png]", removed)
	}
	items, _ := s.ListClipboard("image", 100)
	var paths []string
	for _, it := range items {
		paths = append(paths, it.ImagePath)
	}
	sort.Strings(paths)
	if !reflect.DeepEqual(paths, []string{"/img/new.png", "/img/pin.png"}) {
		t.Errorf("remaining image paths = %v", paths)
	}
	if removed, err := s.PruneClipboardImages(0); err != nil || len(removed) != 0 {
		t.Errorf("zero limit prune = %v, %v; want no-op", removed, err)
	}
}

func TestAppsRatesUsageMeta(t *testing.T) {
	s := openTest(t)
	t0 := time.Unix(1_700_000_000, 0)
	apps := []AppRecord{
		{Path: "/Applications/A.app", Name: "A", DisplayName: "App A", BundleID: "com.a", Names: []string{"A", "甲"}, UpdatedAt: t0},
		{Path: "/Applications/B.app", Name: "B", DisplayName: "App B", BundleID: "com.b", Names: []string{"B"}, UpdatedAt: t0},
	}
	if err := s.SyncApps(apps, t0); err != nil {
		t.Fatal(err)
	}
	got, err := s.ListApps()
	if err != nil || len(got) != 2 {
		t.Fatalf("ListApps = %+v, %v", got, err)
	}
	apps2 := []AppRecord{
		{Path: "/Applications/B.app", Name: "B2", DisplayName: "App B2", BundleID: "com.b", Names: []string{"B2"}, UpdatedAt: t0.Add(time.Hour)},
		{Path: "/Applications/C.app", Name: "C", DisplayName: "App C", BundleID: "com.c", Names: []string{"C"}, UpdatedAt: t0.Add(time.Hour)},
	}
	if err := s.SyncApps(apps2, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	got, _ = s.ListApps()
	if len(got) != 2 || got[0].Path != "/Applications/B.app" || got[0].Name != "B2" || got[1].Path != "/Applications/C.app" {
		t.Errorf("synced apps = %+v", got)
	}
	if !reflect.DeepEqual(got[0].Names, []string{"B2"}) {
		t.Errorf("names = %v", got[0].Names)
	}

	if err := s.ReplaceRates(map[string]float64{"USD": 1, "CNY": 7.1}, t0); err != nil {
		t.Fatal(err)
	}
	rates, err := s.ListRates()
	if err != nil || len(rates) != 2 {
		t.Fatalf("ListRates = %+v, %v", rates, err)
	}
	if err := s.ReplaceRates(map[string]float64{"EUR": 1}, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	rates, _ = s.ListRates()
	if len(rates) != 1 || rates[0].Code != "EUR" || !rates[0].FetchedAt.Equal(t0.Add(time.Hour)) {
		t.Errorf("replaced rates = %+v", rates)
	}

	if err := s.BumpUsage("app:a", t0); err != nil {
		t.Fatal(err)
	}
	if err := s.BumpUsage("app:a", t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := s.BumpUsage("sys:lock", t0); err != nil {
		t.Fatal(err)
	}
	usage, err := s.GetUsage()
	if err != nil || usage["app:a"].Count != 2 || !usage["app:a"].LastUsedAt.Equal(t0.Add(time.Minute)) || usage["sys:lock"].Count != 1 {
		t.Errorf("usage = %+v, %v", usage, err)
	}

	if err := s.SetMeta("k", "v"); err != nil {
		t.Fatal(err)
	}
	if v, ok, err := s.GetMeta("k"); err != nil || !ok || v != "v" {
		t.Errorf("GetMeta = %q, %v, %v", v, ok, err)
	}
	if _, ok, _ := s.GetMeta("missing"); ok {
		t.Error("GetMeta missing reported ok")
	}
}

func TestFavorites(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	t0 := time.Unix(1_700_000_000, 0)
	if err := s.SetFavorite("app:a", true, t0); err != nil {
		t.Fatal(err)
	}
	if err := s.SetFavorite("sys:lock", true, t0); err != nil {
		t.Fatal(err)
	}
	if err := s.SetFavorite("app:a", false, t0); err != nil {
		t.Fatal(err)
	}
	got, err := s.ListFavorites()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got["sys:lock"] || got["app:a"] {
		t.Errorf("favorites = %v, want only sys:lock", got)
	}
}
