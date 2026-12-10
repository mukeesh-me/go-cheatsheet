// Search test (SPEC.md section 9). Run after a build: npm run build && npm run test:search
//
// Loads the local search index from the build output with the same options as the site,
// runs each query, and requires an accepted entry in the first three results.
//
// A query whose accepted pages are not written yet is skipped, with the reason. Anchors of
// pages that are not written yet are the planned targets: correct them when the page is
// written. Phase 1 ends only when no query is skipped.
import assert from 'node:assert/strict'
import { existsSync, readdirSync } from 'node:fs'
import { test } from 'node:test'
import { fileURLToPath, pathToFileURL } from 'node:url'
import MiniSearch from 'minisearch'
import { miniSearchOptions, searchOptions } from './search.ts'

const TOP = 3

// Query -> accepted entries ("/page#id"). Any one of them in the top three passes.
const QUERIES: Record<string, string[]> = {
  ':=': ['/syntax/variables#short-variable-declaration'],
  '<-': ['/syntax/goroutines-and-channels#receive', '/syntax/goroutines-and-channels#send'],
  iota: ['/syntax/constants#iota'],
  defer: ['/syntax/defer-panic-recover#defer'],
  recover: ['/syntax/defer-panic-recover#recover', '/builtins/functions#recover'],
  select: ['/syntax/goroutines-and-channels#select'],
  'type switch': ['/syntax/interfaces#type-switch'],
  'type assertion': ['/syntax/interfaces#type-assertion'],
  'generic method': ['/syntax/generics#generic-methods', '/syntax/methods#generic-methods'],
  constraint: ['/syntax/generics#constraints'],
  tilde: ['/syntax/generics#underlying-type-terms'],
  'range over function': ['/syntax/loops#range-over-function'],
  'struct tag': ['/syntax/structs#field-tags'],
  embedding: ['/syntax/structs#embedded-fields', '/syntax/interfaces#embedded-interfaces'],
  goroutine: ['/syntax/goroutines-and-channels#go-statement'],
  'make vs new': ['/syntax/pointers#new', '/builtins/functions#make', '/builtins/functions#new'],
  'slice capacity': ['/syntax/slices#len-and-cap', '/syntax/slices#full-slice-expressions', '/syntax/slices#growth'],
  variadic: ['/syntax/functions#variadic'],
  'method value': ['/syntax/methods#method-values'],
  fallthrough: ['/syntax/conditionals#fallthrough'],
}

const docs = fileURLToPath(new URL('../', import.meta.url))
const written = (entry: string) => existsSync(`${docs}${entry.slice(1).split('#')[0]}.md`)

const dist = fileURLToPath(new URL('./dist/assets/chunks/', import.meta.url))
const base = (process.env.VITEPRESS_BASE || '/').replace(/\/$/, '')

async function loadIndex(): Promise<MiniSearch> {
  const file = readdirSync(dist).find((f) => f.startsWith('@localSearchIndexroot.'))
  assert.ok(file, 'no search index in the build output; run npm run build first')
  const json: string = (await import(pathToFileURL(dist + file).href)).default
  return MiniSearch.loadJSON(json, {
    fields: ['title', 'titles', 'text'],
    storeFields: ['title', 'titles'],
    searchOptions,
    ...miniSearchOptions,
  })
}

const index = await loadIndex()

for (const [query, all] of Object.entries(QUERIES)) {
  const accepted = all.filter(written)
  const skip = accepted.length ? false : `not written yet: ${[...new Set(all.map((e) => e.split('#')[0]))].join(', ')}`
  test(`search "${query}"`, { skip }, () => {
    const top = index
      .search(query)
      .slice(0, TOP)
      .map((r) => String(r.id).slice(base.length))
    assert.ok(
      top.some((id) => accepted.includes(id)),
      `expected one of ${accepted.join(', ')} in the first ${TOP} results, got: ${top.join(', ') || '(none)'}`,
    )
  })
}
