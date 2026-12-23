# Third-party notices

termcast itself is licensed under the MIT License; see `LICENSE`.

termcast uses the following open-source projects and datasets. License texts
remain with their respective copyright holders.

## fzf (matching algorithm)

`internal/fuzzy` imports `github.com/junegunn/fzf/src/algo` and
`github.com/junegunn/fzf/src/util` from fzf v0.76.0 for the fuzzy matching and
ranking algorithm.

The MIT License (MIT)

Copyright (c) 2013-2026 Junegunn Choi

Permission is hereby granted, free of charge, to any person obtaining a copy of
this software and associated documentation files (the "Software"), to deal in
the Software without restriction, including without limitation the rights to
use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of
the Software, and to permit persons to whom the Software is furnished to do so,
subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

## Emoji data

`internal/emoji/data/emoji.json` is generated from emojibase-data v18.0.0
(https://github.com/milesj/emojibase), MIT License, Copyright (c) 2017-2019
Miles Johnson. The license text is available in `internal/emoji/data/LICENSE`.
Chinese labels and tags come from Unicode CLDR annotations distributed through
emojibase; see the Unicode CLDR project for the CLDR data license and terms.

## Charmbracelet libraries

- Bubble Tea v2.4.1 (`charm.land/bubbletea/v2`) — MIT License, Copyright (c) 2020-2026 Charmbracelet, Inc
- Lip Gloss v2.1.1 (`charm.land/lipgloss/v2`) — MIT License, Copyright (c) 2021-2026 Charmbracelet, Inc
- Bubbles v2.2.2 (`charm.land/bubbles/v2`) — MIT License, Copyright (c) 2020-2026 Charmbracelet, Inc

## Browser terminal

- xterm.js v6.0.0, `@xterm/addon-fit` v0.11.0 and `@xterm/addon-image` v0.9.0 — MIT License, Copyright (c) 2017-2019 The xterm.js authors. Embedded assets and license texts live in `internal/webterm/assets/`.
- `github.com/creack/pty` v1.1.24 — MIT License, Copyright (c) 2011 Keith Rarick
- `github.com/gorilla/websocket` v1.5.3 — BSD 2-Clause License, Copyright (c) 2013 The Gorilla WebSocket Authors

## Other Go dependencies

- `github.com/BurntSushi/toml` v1.6.0 — MIT License
- `howett.net/plist` v1.0.1 — BSD 2-Clause License, Copyright (c) 2013, Dustin L. Howett
- `modernc.org/sqlite` v1.44.3 — BSD 3-Clause License, Copyright (c) 2017 The Sqlite Authors
- Transitive dependencies in `go.mod` retain their own licenses (including MIT,
  BSD and ISC licenses); see the module cache for their license files.
