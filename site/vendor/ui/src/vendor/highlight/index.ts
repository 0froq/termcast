// The vendored grammar files are plain JavaScript. The surface they expose is typed here.
import core from './core.js'
import bash from './languages/bash.js'
import css from './languages/css.js'
import javascript from './languages/javascript.js'
import json from './languages/json.js'
import markdown from './languages/markdown.js'
import python from './languages/python.js'
import typescript from './languages/typescript.js'
import xml from './languages/xml.js'

interface HighlightResult {
  value: string
}

interface HighlightCore {
  registerLanguage(name: string, language: unknown): void
  getLanguage(name: string): unknown
  highlight(code: string, options: { language: string; ignoreIllegals?: boolean }): HighlightResult
}

export const hljs = core as HighlightCore
export const grammars = { bash, css, javascript, json, markdown, python, typescript, xml }
