// Run with: npm test (node --test). Node strips the TypeScript types.
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { decorateFence, parseFence, PROGRAM_BUTTON } from './fence.ts'

test('parse the snippet formats of SPEC.md section 8.3', () => {
  assert.deepEqual(parseFence('go body imports=fmt,strings'), { lang: 'go', kind: 'body', imports: ['fmt', 'strings'] })
  assert.deepEqual(parseFence('go body'), { lang: 'go', kind: 'body', imports: [] })
  assert.deepEqual(parseFence('go'), { lang: 'go', kind: 'file', imports: [] })
  assert.deepEqual(parseFence('go norun'), { lang: 'go', kind: 'norun', imports: [] })
  assert.deepEqual(parseFence('gomod'), { lang: 'gomod', kind: '', imports: [] })
  assert.deepEqual(parseFence('sh'), { lang: 'sh', kind: '', imports: [] })
})

const HTML =
  '<div class="language-go vp-adaptive-theme"><button title="Copy Code" class="copy"></button><span class="lang">go</span><pre></pre></div>'

test('a body block gets data attributes and the program button after the copy button', () => {
  const out = decorateFence(HTML, 'go body imports=fmt')
  assert.ok(out.startsWith('<div data-snippet="body" data-imports="fmt" class="language-go'))
  assert.ok(out.includes(`class="copy"></button>${PROGRAM_BUTTON}<span class="lang">`))
})

test('a file block gets data attributes but no program button', () => {
  const out = decorateFence(HTML, 'go')
  assert.ok(out.startsWith('<div data-snippet="file" data-imports=""'))
  assert.ok(!out.includes('copy-program'))
})

test('other languages are not changed', () => {
  assert.equal(decorateFence(HTML, 'sh'), HTML)
})
