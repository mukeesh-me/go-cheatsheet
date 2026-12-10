// Snippet fence formats (SPEC.md section 8.3) and their HTML.
//
// The info string of a fence gives the snippet format, for example "go body imports=fmt,strings".
// VitePress keeps only the language in the HTML. decorateFence() adds the format as data
// attributes and adds the "Copy as program" button to "go body" blocks.
// tools/internal/site/fence.go parses the same info strings for the checks.

export type Fence = {
  lang: string
  /** "body", "file", "norun", or "" for other languages. */
  kind: '' | 'body' | 'file' | 'norun'
  imports: string[]
}

export function parseFence(info: string): Fence {
  const words = info.trim().split(/\s+/).filter(Boolean)
  const lang = words[0] ?? ''
  const fence: Fence = { lang, kind: '', imports: [] }
  if (lang !== 'go') return fence
  fence.kind = 'file'
  for (const word of words.slice(1)) {
    if (word === 'body') fence.kind = 'body'
    else if (word === 'norun') fence.kind = 'norun'
    else if (word.startsWith('imports=')) fence.imports = word.slice(8).split(',').filter(Boolean)
  }
  return fence
}

const escapeAttr = (s: string) => s.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;')

export const PROGRAM_BUTTON =
  '<button title="Copy as program" class="copy-program" aria-label="Copy as program">Copy as program</button>'

export function decorateFence(html: string, info: string): string {
  const fence = parseFence(info)
  if (!fence.kind) return html
  const attrs = `data-snippet="${fence.kind}" data-imports="${escapeAttr(fence.imports.join(','))}"`
  let out = html.replace(/^<div /, `<div ${attrs} `)
  if (fence.kind === 'body') out = out.replace(/(<button [^>]*class="copy"[^>]*><\/button>)/, `$1${PROGRAM_BUTTON}`)
  return out
}
