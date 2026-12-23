package plugins

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestEncodeRequestAndParseResponseRoundTrip(t *testing.T) {
	line, err := EncodeRequest(Request{ID: "q-1", Type: RequestQuery, Query: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(line), "\n") {
		t.Fatalf("encoded request lacks newline: %q", line)
	}
	var decoded Request
	if err := json.Unmarshal(line, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Protocol != ProtocolVersion || decoded.Type != RequestQuery || decoded.Query != "hello" {
		t.Errorf("decoded request = %+v", decoded)
	}

	// An empty query is valid and asks for default items.
	if _, err := EncodeRequest(Request{ID: "q-2", Type: RequestQuery}); err != nil {
		t.Errorf("empty query: %v", err)
	}

	respLine := []byte(`{
		"id": "q-1",
		"type": "results",
		"items": [{
			"id": "item-1",
			"title": "Hello",
			"subtitle": "Greeting",
			"searchable": ["hi", "greeting"],
			"preview": "Preview text",
			"image": "/tmp/demo.png",
			"actions": [
				{"id": "open", "label": "Open"},
				{"id": "send", "label": "Send", "params": [
					{"name": "first", "label": "First"},
					{"name": "second", "label": "Second"}
				]}
			]
		}]
	}`)
	resp, err := ParseResponse(respLine)
	if err != nil {
		t.Fatal(err)
	}
	if err := resp.ValidateFor(RequestQuery); err != nil {
		t.Fatal(err)
	}
	if len(resp.Items) != 1 || resp.Items[0].ID != "item-1" || resp.Items[0].Title != "Hello" {
		t.Fatalf("items = %+v", resp.Items)
	}
	params := resp.Items[0].Actions[1].Params
	if len(params) != 2 || params[0].Name != "first" || params[1].Name != "second" {
		t.Fatalf("params order = %+v", params)
	}
}

func TestEncodeRequestRejectsInvalidRequests(t *testing.T) {
	cases := []Request{
		{Type: "bogus"},
		{ID: "1", Type: "bogus"},
		{ID: "1", Type: RequestInvoke, Action: "open"},
		{ID: "1", Type: RequestInvoke, ItemID: "item"},
		{ID: "1", Type: RequestPreview},
	}
	for _, req := range cases {
		if _, err := EncodeRequest(req); err == nil {
			t.Errorf("EncodeRequest(%+v): expected error", req)
		}
	}
}

func TestParseResponseAndValidationErrors(t *testing.T) {
	if _, err := ParseResponse([]byte("")); err == nil {
		t.Error("empty line: expected error")
	}
	if _, err := ParseResponse([]byte("{bad")); err == nil {
		t.Error("bad JSON: expected error")
	}
	if _, err := ParseResponse([]byte(`{"type":"results"}`)); err == nil {
		t.Error("missing id: expected error")
	}
	if _, err := ParseResponse([]byte(`{"id":"1","type":"bogus"}`)); err == nil {
		t.Error("unknown type: expected error")
	}

	validError, err := ParseResponse([]byte(`{"id":"1","type":"error","error":"boom"}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := validError.ValidateFor(RequestQuery); err != nil {
		t.Fatalf("error response validation: %v", err)
	}
	emptyError, _ := ParseResponse([]byte(`{"id":"1","type":"error"}`))
	if err := emptyError.ValidateFor(RequestQuery); err == nil {
		t.Error("error response without error text: expected error")
	}

	cases := []struct {
		name    string
		reqType string
		body    string
		want    string
	}{
		{"wrong response type", RequestQuery, `{"id":"1","type":"preview"}`, "unexpected"},
		{"result bad display", RequestInvoke, `{"id":"1","type":"result","ok":true,"display":"popup"}`, "invalid display"},
		{"failed result no error", RequestInvoke, `{"id":"1","type":"result","ok":false}`, "requires error"},
		{"item missing id", RequestQuery, `{"id":"1","type":"results","items":[{"title":"T"}]}`, "id is required"},
		{"item missing title", RequestQuery, `{"id":"1","type":"results","items":[{"id":"a"}]}`, "title is required"},
		{"duplicate item id", RequestQuery, `{"id":"1","type":"results","items":[{"id":"a","title":"A"},{"id":"a","title":"B"}]}`, "duplicate id"},
		{"action missing id", RequestQuery, `{"id":"1","type":"results","items":[{"id":"a","title":"A","actions":[{"label":"Open"}]}]}`, "action id"},
		{"duplicate action id", RequestQuery, `{"id":"1","type":"results","items":[{"id":"a","title":"A","actions":[{"id":"x"},{"id":"x"}]}]}`, "duplicate action"},
		{"param missing name", RequestQuery, `{"id":"1","type":"results","items":[{"id":"a","title":"A","actions":[{"id":"x","params":[{"label":"X"}]}]}]}`, "name is required"},
		{"duplicate param", RequestQuery, `{"id":"1","type":"results","items":[{"id":"a","title":"A","actions":[{"id":"x","params":[{"name":"p"},{"name":"p"}]}]}]}`, "duplicate param"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := ParseResponse([]byte(tc.body))
			if err != nil {
				t.Fatalf("ParseResponse: %v", err)
			}
			err = resp.ValidateFor(tc.reqType)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("ValidateFor = %v, want containing %q", err, tc.want)
			}
		})
	}
}

func TestNormalizeImagePath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	accepted := map[string]string{
		"/tmp/a.png":   "/tmp/a.png",
		"/tmp/a.JPG":   "/tmp/a.JPG",
		"/tmp/a.jpeg":  "/tmp/a.jpeg",
		"/tmp/a.gif":   "/tmp/a.gif",
		"~/pics/a.png": filepath.Join(home, "pics/a.png"),
	}
	for input, want := range accepted {
		if got := NormalizeImagePath(input); got != want {
			t.Errorf("NormalizeImagePath(%q) = %q, want %q", input, got, want)
		}
	}
	for _, input := range []string{"", "  ", "/tmp/a.webp", "/tmp/a.heic", "/tmp/a", "~other/a.png"} {
		if got := NormalizeImagePath(input); got != "" {
			t.Errorf("NormalizeImagePath(%q) = %q, want empty", input, got)
		}
	}
}
