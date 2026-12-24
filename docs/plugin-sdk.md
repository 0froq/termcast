# termcast Plugin SDK v1

Plugin SDK v1 lets one persistent child process add dynamic candidates to
termcast. Plugins can contribute root search results, own a prefix view, declare
ordered action parameters, show text previews and render local images inline.

The implementation lives in `internal/plugins` and the TUI integration lives in
`internal/tui/plugins.go`.

## Discovery and configuration

Plugin manifests are top-level `*.toml` files in `[plugins] dirs`:

```toml
[plugins]
dirs = ["~/.config/termcast/plugins"]
```

The default directory is `~/.config/termcast/plugins`. Missing directories are
skipped. Invalid manifests are reported in the status bar while valid manifests
keep working. Manifests are loaded when the TUI starts.

The plugin ID is the lowercased filename without `.toml`. It must match
`[a-z0-9][a-z0-9_-]*`, and IDs must be unique across all configured
directories.

## Manifest reference

```toml
name = "Demo"
description = "Demo plugin with text, image preview, actions and parameters"
command = "python3"
args = ["~/.config/termcast/plugins/demo.py"]
mode = "both"
prefix = "demo"
enabled = true
timeout_ms = 3000
```

| Field | Required | Default | Meaning |
| --- | --- | --- | --- |
| `name` | yes | | Display name used in errors, views and labels |
| `description` | no | | Searchable text and prefix view hint |
| `command` | yes | | Executable, with leading `~/` expanded |
| `args` | no | `[]` | Argument list, each entry with leading `~/` expanded |
| `mode` | no | `prefix` if `prefix` is set, otherwise `root` | `root`, `prefix` or `both` |
| `prefix` | for `prefix` / `both` | | Lowercased keyword that opens the plugin view |
| `enabled` | no | `true` | Disabled manifests are ignored |
| `timeout_ms` | no | `3000` | Per-request timeout in milliseconds, range `100..30000` |

Modes:

- `root` contributes candidates to root search for non-empty queries.
- `prefix` owns a prefix view such as `demo ` and only queries in that view.
- `both` does both.
- A prefix must match `[a-z0-9][a-z0-9_-]*`. A prefix conflict with a built-in
  configured prefix or an earlier plugin skips that prefix registration and
  reports an error; root contribution, when configured, still works.

`prefix` with `mode = "root"` is rejected. `mode = "prefix"` or `mode = "both"`
without `prefix` is rejected.

## Process lifecycle

- termcast starts one process per enabled plugin lazily on the first request.
- The same process stays alive across queries, previews and invokes.
- The process runs in the effective termcast working directory and receives that
  directory as `cwd` in query requests.
- After a process crash, EOF or protocol error, pending requests fail and the
  next request starts a fresh process.
- Closing termcast closes every plugin process.

## Wire format

stdin and stdout use UTF-8 JSON Lines: one JSON object per line. termcast writes
one request line and reads response lines. A response must repeat the request
`id`; responses may arrive out of order. Blank lines and responses with unknown
or canceled IDs are ignored. A response line is limited to 4 MiB.

Every termcast request includes `"protocol": 1`. Plugins should ignore unknown
fields for forward compatibility.

### Requests

`query` asks for candidates. It is sent after an 80 ms debounce. In root mode it
is sent only for non-empty queries; in a plugin prefix view an empty query is
sent so the plugin can return its default items.

```json
{"id":"query-1","type":"query","protocol":1,"query":"hello","cwd":"/path/to/project"}
```

`preview` asks for preview text and an image for the currently selected item.
It is sent at most once per item for each query change.

```json
{"id":"preview-2","type":"preview","protocol":1,"item_id":"hello"}
```

`invoke` runs one action. `params` contains values keyed by parameter `name`.

```json
{"id":"invoke-3","type":"invoke","protocol":1,"item_id":"hello","action":"greet","params":{"name":"Ada","punct":"?"}}
```

### Responses

A successful `query` response uses `type: "results"`:

```json
{
  "id": "query-1",
  "type": "results",
  "items": [
    {
      "id": "hello",
      "title": "Say Hello",
      "subtitle": "Plugin demo item",
      "searchable": ["hello", "greeting", "hi"],
      "preview": "A demo plugin item.",
      "image": "/tmp/demo.png",
      "actions": [
        {"id": "open", "label": "Open"},
        {
          "id": "greet",
          "label": "Greet",
          "params": [
            {"name": "name", "label": "Name", "placeholder": "Ada", "default": "World"},
            {"name": "punct", "label": "Punctuation", "default": "!"}
          ]
        }
      ]
    }
  ]
}
```

A `preview` response uses `type: "preview"`:

```json
{"id":"preview-2","type":"preview","preview":"Detail text","image":"/tmp/demo.png"}
```

An `invoke` response uses `type: "result"`:

```json
{"id":"invoke-3","type":"result","ok":true,"display":"inline","output":"Hello, Ada?","message":"Greeted"}
```

Any request may instead receive `type: "error"`:

```json
{"id":"query-1","type":"error","error":"something went wrong"}
```

### Items

| Field | Required | Meaning |
| --- | --- | --- |
| `id` | yes | Unique item ID within one `results` response |
| `title` | yes | Candidate title and searchable text |
| `subtitle` | no | Secondary row text and searchable text |
| `searchable` | no | Extra strings used for matching |
| `preview` | no | Text shown in the preview pane before a `preview` response |
| `image` | no | Local image path (`png`, `jpg`, `jpeg` or `gif`) |
| `actions` | no | Ordered actions; the first action runs on Enter |

Item and action/parameter validation is strict per response: missing IDs or
titles, duplicate item or action IDs, duplicate parameter names and malformed
responses fail that plugin request with a protocol error. Other plugins and the
TUI stay responsive.

### Actions and ordered parameters

Each action has a non-empty `id`, optional `label` (defaults to the ID), optional
`confirm` and `destructive` flags, and an ordered `params` array.

Each parameter has a required unique `name` and optional `label`, `placeholder`
and `default`. When the action runs, termcast opens its existing argument prompt
and asks for parameters in declaration order, prefilling `default`. Completed
values are sent to the plugin as the name-keyed `params` object.

The Action Panel lists every plugin action for the selected item and adds the
usual Pin to top action.

### Images

`image` values are local paths with extension `.png`, `.jpg`, `.jpeg` or `.gif`
(case-insensitive). A leading `~/` is expanded. Unsupported extensions are
ignored and the rest of the item still renders. Supported images render through
termcast's existing inline image preview path, including app-icon style cell
sizing and the terminal image protocol used for clipboard images.

### Invoke display modes

`display` controls what happens after an `invoke` result:

| Value | Behavior on `ok: true` |
| --- | --- |
| omitted or `silent` | Shows `message` (or `output`, or `Done`) in the status bar and stays open |
| `status` | Shows `message` (or `output`) in the status bar and stays open |
| `inline` | Shows a copyable inline output card using `output` (or `message`) |
| `fullOutput` | Shows a scrollable full output view using `output` (or `message`) |

If `ok` is false, `error` is required and shown in the status bar; the TUI stays
open. Transport failures, timeouts and protocol errors are also shown in the
status bar and never terminate the TUI.

## Timeouts, cancellation and error isolation

Every request has its own timeout from the manifest `timeout_ms`. A timed-out
request fails with a plugin-scoped error and its pending ID is dropped. The
process stays alive; a late response is ignored.

When the query changes or the view switches, termcast cancels the previous
plugin query context and ignores its response. In root mode all root-enabled
plugins are queried concurrently and independently, so one failing or slow
plugin does not block or hide results from the others.

Query errors are shown in the status bar. In a plugin prefix view the empty
state also displays the error. Crashes, malformed lines and invalid response
schemas fail pending requests for that plugin and restart its process on the
next request.

## Example plugin

A runnable Python example is in `examples/plugins/demo.py` with
`examples/plugins/demo.toml`. It demonstrates text and image items, preview
requests, ordered parameters with defaults, invoke results and image paths.

```sh
mkdir -p ~/.config/termcast/plugins
cp examples/plugins/demo.py examples/plugins/demo.toml ~/.config/termcast/plugins/
termcast
```

Try `hello` in root search, `demo ` for the prefix view, `Greet` from the action
panel (`Ctrl+K`), and `demo image` to see the generated PNG preview.

You can also drive the example without the TUI:

```sh
printf '%s\n' \
  '{"id":"q1","type":"query","protocol":1,"query":"hello"}' \
  '{"id":"p1","type":"preview","protocol":1,"item_id":"image"}' \
  '{"id":"i1","type":"invoke","protocol":1,"item_id":"hello","action":"greet","params":{"name":"Ada","punct":"?"}}' \
  | python3 examples/plugins/demo.py
```

## Notes

- Plugin stdout is reserved for protocol responses. Write diagnostics to stderr;
  stderr is currently discarded.
- termcast does not sandbox plugins. Only install manifests and executables you
  trust.
- Plugins should handle broken pipe/EOF on stdin by exiting cleanly.
- The protocol is versioned by `protocol: 1`. Backward-compatible fields may be
  added; unknown response types and invalid schemas are rejected.
