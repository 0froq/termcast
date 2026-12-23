/**
 * Syntax colors, taken from lig's paper palette (light-paper and dark-paper).
 *
 * The roles follow lig's capture map: keywords, members and properties are the
 * ordinary ink, strings and comments step back, numbers and constants are blue,
 * types are a quieter blue, functions are the strongest orange and calls a step
 * quieter, and tags, modules and modifiers are green.
 *
 * These are literal colors on purpose. The `--ui-*` contract has no room for a
 * syntax ramp, and these two themes are the palette this library's paper already
 * uses. A consumer that wants another palette passes its own spans to CodeBlock.
 */
export const SYNTAX = {
  keyword: 'light-dark(#5f5d59, #b9b7b2)',
  comment: 'light-dark(#9a9893, #7c7a75)',
  string: 'light-dark(#9a9893, #7c7a75)',
  number: 'light-dark(#6875d8, #95a4f6)',
  constant: 'light-dark(#6875d8, #95a4f6)',
  special: 'light-dark(#5560c1, #afbcff)',
  type: 'light-dark(#7b8bf0, #8390d3)',
  function: 'light-dark(#af6100, #f5b076)',
  call: 'light-dark(#cc7200, #e6964f)',
  tag: 'light-dark(#38964d, #73c07f)',
  tagStrong: 'light-dark(#1d8139, #94d39c)',
  punctuation: 'light-dark(#9a9893, #7c7a75)',
  variable: 'light-dark(#2f2e2a, #f4f2ec)',
} as const

export type SyntaxRole = keyof typeof SYNTAX

/** highlight.js class names that paint a token, mapped onto the lig roles. */
export const SYNTAX_CLASS: Record<string, SyntaxRole> = {
  'hljs-keyword': 'keyword',
  'hljs-built_in': 'tagStrong',
  'hljs-type': 'type',
  'hljs-literal': 'constant',
  'hljs-number': 'number',
  'hljs-string': 'string',
  'hljs-regexp': 'special',
  'hljs-subst': 'variable',
  'hljs-symbol': 'constant',
  'hljs-class': 'type',
  'hljs-function': 'function',
  'hljs-title': 'function',
  'hljs-title.function_': 'function',
  'hljs-title.class_': 'type',
  'hljs-title.function_.invoke__': 'call',
  'hljs-params': 'tag',
  'hljs-comment': 'comment',
  'hljs-doctag': 'comment',
  'hljs-meta': 'tag',
  'hljs-meta-keyword': 'tag',
  'hljs-meta-string': 'string',
  'hljs-attr': 'keyword',
  'hljs-attribute': 'keyword',
  'hljs-variable': 'variable',
  'hljs-variable.language_': 'special',
  'hljs-variable.constant_': 'constant',
  'hljs-property': 'keyword',
  'hljs-operator': 'keyword',
  'hljs-punctuation': 'punctuation',
  'hljs-tag': 'tag',
  'hljs-name': 'tagStrong',
  'hljs-selector-tag': 'tagStrong',
  'hljs-selector-class': 'tag',
  'hljs-selector-id': 'special',
  'hljs-bullet': 'tag',
  'hljs-code': 'string',
  'hljs-emphasis': 'comment',
  'hljs-strong': 'variable',
  'hljs-link': 'constant',
  'hljs-template-tag': 'tag',
  'hljs-template-variable': 'variable',
  'hljs-addition': 'tag',
  'hljs-deletion': 'special',
}
