// Run with: npm test (node --test). Node strips the TypeScript types.
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { isTypingTarget, neighbour, normalizePath, pageOrder } from './page-keys.ts'

const SIDEBAR = [
  {
    text: 'Syntax',
    items: [
      { text: 'Basics', items: [{ link: '/syntax/literals' }, { link: '/syntax/assignment' }] },
      { text: 'Strings', items: [{ link: '/syntax/f-strings' }] },
    ],
  },
  { text: 'Reference', items: [{ link: '/stdlib' }] },
]

test('order is the home page, then the sidebar from top to bottom', () => {
  assert.deepEqual(pageOrder(SIDEBAR), ['/', '/syntax/literals', '/syntax/assignment', '/syntax/f-strings', '/stdlib'])
})

test('paths are normalized for the base, .html, index, and a trailing slash', () => {
  assert.equal(normalizePath('/python-cheatsheet/syntax/loops', '/python-cheatsheet/'), '/syntax/loops')
  assert.equal(normalizePath('/python-cheatsheet/syntax/loops.html', '/python-cheatsheet/'), '/syntax/loops')
  assert.equal(normalizePath('/python-cheatsheet/', '/python-cheatsheet/'), '/')
  assert.equal(normalizePath('/python-cheatsheet/index.html', '/python-cheatsheet/'), '/')
  assert.equal(normalizePath('/syntax/loops/', '/'), '/syntax/loops')
})

test('previous and next page, and nothing past either end', () => {
  const order = pageOrder(SIDEBAR)
  assert.equal(neighbour(order, '/syntax/assignment', 1), '/syntax/f-strings')
  assert.equal(neighbour(order, '/syntax/assignment', -1), '/syntax/literals')
  assert.equal(neighbour(order, '/syntax/literals', -1), '/')
  assert.equal(neighbour(order, '/', -1), null)
  assert.equal(neighbour(order, '/stdlib', 1), null)
  assert.equal(neighbour(order, '/no/such-page', 1), null)
})

test('keys typed into a field do not change the page', () => {
  assert.equal(isTypingTarget({ tagName: 'INPUT' }), true)
  assert.equal(isTypingTarget({ tagName: 'TEXTAREA' }), true)
  assert.equal(isTypingTarget({ tagName: 'DIV', isContentEditable: true }), true)
  assert.equal(isTypingTarget({ tagName: 'BODY' }), false)
  assert.equal(isTypingTarget(null), false)
})
