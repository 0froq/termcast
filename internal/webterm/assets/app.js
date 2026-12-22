(() => {
  const token = new URLSearchParams(location.search).get('token') || ''
  const status = document.getElementById('status')
  const container = document.getElementById('terminal')

  function setStatus(text, state) {
    status.textContent = text
    status.dataset.state = state || ''
  }

  if (!token) {
    setStatus('missing token', 'error')
    return
  }
  if (!window.Terminal || !window.FitAddon) {
    setStatus('terminal assets failed to load', 'error')
    return
  }

  const term = new Terminal({
    cursorBlink: true,
    fontFamily: '"LXGW Bright Code TC", "Geist Mono", ui-monospace, SFMono-Regular, Menlo, monospace',
    fontSize: 14,
    lineHeight: 1.0,
    macOptionIsMeta: true,
    scrollback: 5000,
    theme: {
      background: '#11131A',
      foreground: '#E4E7EF',
      cursor: '#7AA2F7',
      cursorAccent: '#11131A',
      selectionBackground: '#242936',
      black: '#1E2330',
      red: '#FF9B9B',
      green: '#8CE99A',
      yellow: '#FFD479',
      blue: '#7AA2F7',
      magenta: '#C4A7E7',
      cyan: '#9CDCFE',
      white: '#E4E7EF',
      brightBlack: '#5F6779',
      brightRed: '#FFB3B3',
      brightGreen: '#A9F0B5',
      brightYellow: '#FFE0A3',
      brightBlue: '#A9C4FF',
      brightMagenta: '#D7C1F5',
      brightCyan: '#B5E7FF',
      brightWhite: '#FFFFFF',
    },
  })
  if (window.ImageAddon && window.ImageAddon.ImageAddon) {
    term.loadAddon(new window.ImageAddon.ImageAddon({
      sixelSupport: false,
      iipSupport: true,
    }))
  }

  const fit = new FitAddon.FitAddon()
  term.loadAddon(fit)
  term.open(container)
  fit.fit()

  const wsProtocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
  const ws = new WebSocket(`${wsProtocol}//${location.host}/ws?token=${encodeURIComponent(token)}`)
  ws.binaryType = 'arraybuffer'

  let resizeTimer = 0

  function sendResize() {
    if (ws.readyState !== WebSocket.OPEN) return
    ws.send(JSON.stringify({ type: 'resize', cols: term.cols, rows: term.rows }))
  }

  function fitTerminal() {
    try {
      fit.fit()
    } catch {
      return
    }
    sendResize()
  }

  function scheduleFit() {
    window.clearTimeout(resizeTimer)
    resizeTimer = window.setTimeout(fitTerminal, 50)
  }

  ws.addEventListener('open', () => {
    fitTerminal()
    term.focus()
    setStatus('connected', 'ok')
  })

  ws.addEventListener('message', (event) => {
    if (typeof event.data === 'string') {
      let message
      try {
        message = JSON.parse(event.data)
      } catch {
        return
      }
      if (message.type === 'exit') {
        setStatus(`exited (${message.code})`, message.code === 0 ? '' : 'error')
      } else if (message.type === 'error') {
        setStatus(message.message || 'session error', 'error')
      }
      return
    }
    term.write(new Uint8Array(event.data))
  })

  ws.addEventListener('close', () => {
    if (status.dataset.state !== 'error') setStatus('disconnected', '')
  })

  ws.addEventListener('error', () => {
    setStatus('connection failed', 'error')
  })

  term.onData((data) => {
    if (ws.readyState === WebSocket.OPEN) {
      ws.send(new TextEncoder().encode(data))
    }
  })

  window.addEventListener('resize', scheduleFit)
  new ResizeObserver(scheduleFit).observe(container)
})()
