package snippets

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func writeSnippet(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadDirAndRender(t *testing.T) {
	dir := t.TempDir()
	writeSnippet(t, dir, "hello.toml", `
title = "问候"
description = "带名字的问候"
keywords = ["hi", "问候"]
content = "Hi {argument name=\"名字\"}! Today is {date}. Copy: {clipboard}{cursor}"
`)
	writeSnippet(t, dir, "plain.toml", `
title = "格式"
content = "D={date} T={time} DT={datetime} F={date:2006/01/02} TF={time:15:04:05}"
`)
	list, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("LoadDir = %+v, want 2", list)
	}
	byTitle := map[string]Snippet{}
	for _, s := range list {
		byTitle[s.Title] = s
	}
	hello := byTitle["问候"]
	if hello.Description != "带名字的问候" || len(hello.Keywords) != 2 || hello.Path == "" {
		t.Errorf("hello snippet = %+v", hello)
	}
	args := FindArgs(hello.Content)
	if !reflect.DeepEqual(args, []string{"名字"}) {
		t.Errorf("FindArgs = %v, want [名字]", args)
	}
	now := time.Date(2026, 12, 21, 9, 5, 6, 0, time.UTC)
	rendered, ok := Render(hello.Content, RenderOptions{
		Now: now, Clipboard: "CB", Args: map[string]string{"名字": "小明"},
	})
	if !ok || rendered != "Hi 小明! Today is 2026-12-21. Copy: CB" {
		t.Errorf("Render = %q, %v", rendered, ok)
	}
	if _, ok := Render(hello.Content, RenderOptions{Now: now}); ok {
		t.Error("Render without required arg should fail")
	}

	rendered, ok = Render(byTitle["格式"].Content, RenderOptions{Now: now})
	want := "D=2026-12-21 T=09:05 DT=2026-12-21 09:05 F=2026/12/21 TF=09:05:06"
	if !ok || rendered != want {
		t.Errorf("Render formats = %q, %v; want %q", rendered, ok, want)
	}

	if got := FindArgs("{input} and {argument name='项目'} {input}"); !reflect.DeepEqual(got, []string{"input", "项目"}) {
		t.Errorf("FindArgs mixed = %v", got)
	}
	if _, ok := Render("{input}!", RenderOptions{Args: map[string]string{"input": "X"}}); !ok {
		t.Error("Render {input} with arg failed")
	}
}

func TestLoadDirKeepsValidFilesAndReportsErrors(t *testing.T) {
	dir := t.TempDir()
	writeSnippet(t, dir, "a_good.toml", `title = "Good"`+"\n"+`content = "ok"`)
	writeSnippet(t, dir, "b_bad.toml", `title = "Bad"`)
	list, err := LoadDir(dir)
	if len(list) != 1 || list[0].Title != "Good" {
		t.Fatalf("LoadDir mixed = %+v, want Good kept", list)
	}
	if err == nil || !strings.Contains(err.Error(), "b_bad.toml") {
		t.Errorf("LoadDir mixed err = %v, want b_bad.toml error", err)
	}
}

func TestLoadDirErrorsAndMissing(t *testing.T) {
	if got, err := LoadDir(filepath.Join(t.TempDir(), "missing")); err != nil || len(got) != 0 {
		t.Errorf("missing dir = %v, %v", got, err)
	}
	dir := t.TempDir()
	writeSnippet(t, dir, "bad.toml", `title = "bad"`)
	if _, err := LoadDir(dir); err == nil {
		t.Error("snippet without content: expected error")
	}
	if _, err := LoadDir(dir); err == nil {
		t.Error("snippet without content: expected error")
	}
	bad := t.TempDir()
	writeSnippet(t, bad, "bad.toml", `title = "x" content = [`)
	if _, err := LoadDir(bad); err == nil {
		t.Error("invalid TOML: expected error")
	}
}
