import { grammars, hljs } from '../vendor/highlight'
import { SYNTAX, SYNTAX_CLASS } from '../core/syntax'
import type { CodeSpan } from './types'

hljs.registerLanguage('bash', grammars.bash)
hljs.registerLanguage('css', grammars.css)
hljs.registerLanguage('html', grammars.xml)
hljs.registerLanguage('javascript', grammars.javascript)
hljs.registerLanguage('json', grammars.json)
hljs.registerLanguage('markdown', grammars.markdown)
hljs.registerLanguage('python', grammars.python)
hljs.registerLanguage('typescript', grammars.typescript)
hljs.registerLanguage('vue', grammars.xml)
hljs.registerLanguage('xml', grammars.xml)

/** Aliases a fence might use, resolved to a registered grammar. */
const ALIAS: Record<string, string> = {
  js: 'javascript',
  jsx: 'javascript',
  ts: 'typescript',
  tsx: 'typescript',
  sh: 'bash',
  shell: 'bash',
  zsh: 'bash',
  py: 'python',
  md: 'markdown',
  svg: 'xml',
  vue: 'xml',
}

function decode(text: string): string {
  return text
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/&quot;/g, '"')
    .replace(/&#x27;/g, "'")
    .replace(/&amp;/g, '&')
}

/**
 * Color a source listing with lig's paper palette. An unknown language, or a
 * grammar that fails to parse, comes back as one uncolored span.
 */
export function highlight(code: string, language?: string): CodeSpan[] {
  const named = language ? (ALIAS[language] ?? language) : ''
  if (!named || !hljs.getLanguage(named)) return [{ text: code }]
  let html: string
  try {
    html = hljs.highlight(code, { language: named, ignoreIllegals: true }).value
  } catch {
    return [{ text: code }]
  }
  const spans: CodeSpan[] = []
  const stack: string[] = []
  const pattern = /<span class="([^"]+)">|<\/span>|[^<]+/g
  for (const match of html.matchAll(pattern)) {
    if (match[1]) stack.push(match[1])
    else if (match[0] === '</span>') stack.pop()
    else {
      const role = [...stack]
        .reverse()
        .map(name => SYNTAX_CLASS[name])
        .find(Boolean)
      spans.push({ text: decode(match[0]), color: role ? SYNTAX[role] : undefined })
    }
  }
  return spans.length ? spans : [{ text: code }]
}
