package plugins

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/0froq/termcast/internal/paths"
)

const (
	ProtocolVersion = 1

	RequestQuery   = "query"
	RequestPreview = "preview"
	RequestInvoke  = "invoke"

	ResponseResults = "results"
	ResponsePreview = "preview"
	ResponseResult  = "result"
	ResponseError   = "error"
)

// Request is one JSON line sent from termcast to a plugin process.
type Request struct {
	ID       string            `json:"id"`
	Type     string            `json:"type"`
	Protocol int               `json:"protocol"`
	Query    string            `json:"query,omitempty"`
	Cwd      string            `json:"cwd,omitempty"`
	ItemID   string            `json:"item_id,omitempty"`
	Action   string            `json:"action,omitempty"`
	Params   map[string]string `json:"params,omitempty"`
}

// Param is one ordered action argument declared by a plugin.
type Param struct {
	Name        string `json:"name"`
	Label       string `json:"label,omitempty"`
	Placeholder string `json:"placeholder,omitempty"`
	Default     string `json:"default,omitempty"`
}

// Action is one plugin action shown in the action panel or run on Enter.
type Action struct {
	ID          string  `json:"id"`
	Label       string  `json:"label,omitempty"`
	Params      []Param `json:"params,omitempty"`
	Confirm     string  `json:"confirm,omitempty"`
	Destructive bool    `json:"destructive,omitempty"`
}

// Item is one candidate returned by a plugin query.
type Item struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Subtitle   string   `json:"subtitle,omitempty"`
	Searchable []string `json:"searchable,omitempty"`
	Preview    string   `json:"preview,omitempty"`
	Image      string   `json:"image,omitempty"`
	Actions    []Action `json:"actions,omitempty"`
}

// Response is one JSON line sent from a plugin back to termcast.
type Response struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Items   []Item `json:"items,omitempty"`
	Preview string `json:"preview,omitempty"`
	Image   string `json:"image,omitempty"`
	OK      bool   `json:"ok,omitempty"`
	Output  string `json:"output,omitempty"`
	Message string `json:"message,omitempty"`
	Display string `json:"display,omitempty"`
	Error   string `json:"error,omitempty"`
}

// InvokeResult is the decoded payload of a successful invoke response envelope.
type InvokeResult struct {
	OK      bool
	Output  string
	Message string
	Display string
	Error   string
}

// PreviewResult is the decoded payload of a preview response.
type PreviewResult struct {
	Preview string
	Image   string
}

// EncodeRequest serializes one request as a JSON line.
func EncodeRequest(req Request) ([]byte, error) {
	switch req.Type {
	case RequestQuery, RequestPreview, RequestInvoke:
	default:
		return nil, fmt.Errorf("unknown request type %q", req.Type)
	}
	if strings.TrimSpace(req.ID) == "" {
		return nil, fmt.Errorf("request id is required")
	}
	if req.Type == RequestQuery && req.Query == "" {
		// An empty query is valid and asks for the plugin's default items.
	}
	if req.Type == RequestInvoke {
		if strings.TrimSpace(req.ItemID) == "" {
			return nil, fmt.Errorf("invoke request requires item_id")
		}
		if strings.TrimSpace(req.Action) == "" {
			return nil, fmt.Errorf("invoke request requires action")
		}
	}
	if req.Type == RequestPreview && strings.TrimSpace(req.ItemID) == "" {
		return nil, fmt.Errorf("preview request requires item_id")
	}
	if req.Protocol == 0 {
		req.Protocol = ProtocolVersion
	}
	line, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	return append(line, '\n'), nil
}

// ParseResponse parses and validates one JSON line from a plugin.
func ParseResponse(line []byte) (Response, error) {
	line = []byte(strings.TrimSpace(string(line)))
	if len(line) == 0 {
		return Response{}, fmt.Errorf("empty response line")
	}
	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		return Response{}, fmt.Errorf("invalid response JSON: %w", err)
	}
	if strings.TrimSpace(resp.ID) == "" {
		return Response{}, fmt.Errorf("response id is required")
	}
	switch resp.Type {
	case ResponseResults, ResponsePreview, ResponseResult, ResponseError:
	default:
		return Response{}, fmt.Errorf("unknown response type %q", resp.Type)
	}
	return resp, nil
}

// ValidateFor checks that a response matches the request type and that item,
// action and parameter declarations are well-formed.
func (r Response) ValidateFor(requestType string) error {
	switch r.Type {
	case ResponseError:
		if strings.TrimSpace(r.Error) == "" {
			return fmt.Errorf("error response requires error text")
		}
		return nil
	case ResponseResults:
		if requestType != RequestQuery {
			return fmt.Errorf("unexpected results response for %s", requestType)
		}
		return validateItems(r.Items)
	case ResponsePreview:
		if requestType != RequestPreview {
			return fmt.Errorf("unexpected preview response for %s", requestType)
		}
		return nil
	case ResponseResult:
		if requestType != RequestInvoke {
			return fmt.Errorf("unexpected result response for %s", requestType)
		}
		switch r.Display {
		case "", "silent", "status", "inline", "fullOutput":
		default:
			return fmt.Errorf("invalid display %q", r.Display)
		}
		if !r.OK && strings.TrimSpace(r.Error) == "" {
			return fmt.Errorf("failed result response requires error text")
		}
		return nil
	default:
		return fmt.Errorf("unknown response type %q", r.Type)
	}
}

func validateItems(items []Item) error {
	seenItems := map[string]bool{}
	for i, item := range items {
		id := strings.TrimSpace(item.ID)
		if id == "" {
			return fmt.Errorf("items[%d]: id is required", i)
		}
		if seenItems[id] {
			return fmt.Errorf("items[%d]: duplicate id %q", i, id)
		}
		seenItems[id] = true
		if strings.TrimSpace(item.Title) == "" {
			return fmt.Errorf("items[%d]: title is required", i)
		}
		seenActions := map[string]bool{}
		for j, action := range item.Actions {
			aid := strings.TrimSpace(action.ID)
			if aid == "" {
				return fmt.Errorf("items[%d].actions[%d]: action id is required", i, j)
			}
			if seenActions[aid] {
				return fmt.Errorf("items[%d].actions[%d]: duplicate action id %q", i, j, aid)
			}
			seenActions[aid] = true
			seenParams := map[string]bool{}
			for k, param := range action.Params {
				name := strings.TrimSpace(param.Name)
				if name == "" {
					return fmt.Errorf("items[%d].actions[%d].params[%d]: param name is required", i, j, k)
				}
				if seenParams[name] {
					return fmt.Errorf("items[%d].actions[%d].params[%d]: duplicate param name %q", i, j, k, name)
				}
				seenParams[name] = true
			}
		}
	}
	return nil
}

// NormalizeImagePath expands ~ and returns path only when it has a supported
// local image extension (png, jpg, jpeg or gif).
func NormalizeImagePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	expanded, err := paths.Expand(path)
	if err != nil {
		return ""
	}
	switch strings.ToLower(filepath.Ext(expanded)) {
	case ".png", ".jpg", ".jpeg", ".gif":
		return expanded
	default:
		return ""
	}
}
