// Browser test of the layout. Run after a build: npm run build && npm run test:ui
//
// Serves the build output, starts headless Chrome, and drives it through the Chrome DevTools
// Protocol with the WebSocket client that Node.js has built in. No extra npm packages.
//
// Checks, on desktop and phone widths and in the light and dark themes:
//   sidebar groups, the "On this page" outline, search with "/" and Ctrl+K, the theme class,
//   the phone menu, tables that scroll in their own container, the stdlib filter, the 404
//   search box, and WCAG 2.2 AA text contrast for every visible text node.
//
// Chrome: set CHROME_PATH, or the test looks in the usual places for macOS and Linux.
// Screenshots for a visual review: set UI_SCREENSHOTS to a folder.
import assert from 'node:assert/strict'
import { spawn, type ChildProcess } from 'node:child_process'
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs'
import { createServer, type Server } from 'node:http'
import { tmpdir } from 'node:os'
import { extname, join, normalize, sep } from 'node:path'
import { after, before, test } from 'node:test'
import { fileURLToPath } from 'node:url'

const DIST = fileURLToPath(new URL('./dist/', import.meta.url))
const BASE = process.env.VITEPRESS_BASE || '/'
// The receive operator entry: the search test types "<-" and expects it in the first three results.
const SEARCH_RECEIVE = '/syntax/goroutines-and-channels#receive'
const DESKTOP = { width: 1440, height: 900, mobile: false }
const PHONE = { width: 390, height: 844, mobile: true }

// Every built page is scanned for contrast ('' is the home page).
function builtPages(): string[] {
  const pages = (readdirSync(DIST, { recursive: true }) as string[])
    .map((f) => f.split(sep).join('/'))
    .filter((f) => f.endsWith('.html') && f !== '404.html' && !f.startsWith('assets/'))
    .map((f) => f.replace(/(^|\/)index\.html$/, '').replace(/\.html$/, ''))
  return pages.sort()
}

// --------------------------------------------------------------------------
// Static server for the build output (cleanUrls: /a/b serves /a/b.html)
// --------------------------------------------------------------------------

const TYPES: Record<string, string> = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript',
  '.css': 'text/css',
  '.json': 'application/json',
  '.svg': 'image/svg+xml',
  '.woff2': 'font/woff2',
}

function resolveFile(urlPath: string): string | null {
  if (!urlPath.startsWith(BASE)) return null
  const rel = normalize(decodeURIComponent(urlPath.slice(BASE.length))).replace(/^(\.\.[/\\])+/, '')
  for (const candidate of [rel, `${rel}.html`, join(rel, 'index.html')]) {
    const file = join(DIST, candidate)
    if (existsSync(file) && statSync(file).isFile()) return file
  }
  return null
}

function serve(): Promise<{ server: Server; origin: string }> {
  const server = createServer((req, res) => {
    const file = resolveFile(new URL(req.url ?? '/', 'http://x').pathname)
    const status = file ? 200 : 404
    const body = readFileSync(file ?? join(DIST, '404.html'))
    res.writeHead(status, { 'content-type': TYPES[file ? extname(file) : '.html'] ?? 'application/octet-stream' })
    res.end(body)
  })
  return new Promise((ok) =>
    server.listen(0, '127.0.0.1', () => {
      const { port } = server.address() as { port: number }
      ok({ server, origin: `http://127.0.0.1:${port}` })
    }),
  )
}

// --------------------------------------------------------------------------
// Chrome and the DevTools Protocol
// --------------------------------------------------------------------------

function chromePath(): string {
  const candidates = [
    process.env.CHROME_PATH,
    '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
    '/Applications/Chromium.app/Contents/MacOS/Chromium',
    '/usr/bin/google-chrome',
    '/usr/bin/google-chrome-stable',
    '/usr/bin/chromium',
    '/usr/bin/chromium-browser',
  ]
  const found = candidates.find((p) => p && existsSync(p))
  if (!found) throw new Error('Chrome not found. Set CHROME_PATH to a Chrome or Chromium binary.')
  return found
}

function launchChrome(profile: string): Promise<{ proc: ChildProcess; wsUrl: string }> {
  const args = [
    '--headless=new',
    '--remote-debugging-port=0',
    `--user-data-dir=${profile}`,
    '--no-first-run',
    '--no-default-browser-check',
    '--disable-gpu',
    '--disable-extensions',
    '--hide-scrollbars',
    'about:blank',
  ]
  if (process.getuid?.() === 0) args.unshift('--no-sandbox')
  const proc = spawn(chromePath(), args, { stdio: ['ignore', 'ignore', 'pipe'] })
  return new Promise((ok, fail) => {
    let err = ''
    const timer = setTimeout(() => fail(new Error(`Chrome did not start:\n${err}`)), 20000)
    proc.stderr!.on('data', (chunk: Buffer) => {
      err += chunk
      const m = /DevTools listening on (ws:\/\/\S+)/.exec(err)
      if (m) {
        clearTimeout(timer)
        ok({ proc, wsUrl: m[1] })
      }
    })
    proc.on('exit', (code) => fail(new Error(`Chrome exited with ${code}:\n${err}`)))
  })
}

type Listener = (params: any, sessionId?: string) => void

class Cdp {
  private ws: WebSocket
  private id = 0
  private pending = new Map<number, { ok: (v: any) => void; fail: (e: Error) => void }>()
  private listeners = new Map<string, Set<Listener>>()

  private constructor(ws: WebSocket) {
    this.ws = ws
    ws.addEventListener('message', (ev) => {
      const msg = JSON.parse(String(ev.data))
      if (msg.id !== undefined) {
        const p = this.pending.get(msg.id)
        this.pending.delete(msg.id)
        if (msg.error) p?.fail(new Error(`${msg.error.message} ${msg.error.data ?? ''}`))
        else p?.ok(msg.result)
      } else {
        for (const fn of this.listeners.get(msg.method) ?? []) fn(msg.params, msg.sessionId)
      }
    })
  }

  static connect(url: string): Promise<Cdp> {
    const ws = new WebSocket(url)
    return new Promise((ok, fail) => {
      ws.addEventListener('open', () => ok(new Cdp(ws)))
      ws.addEventListener('error', () => fail(new Error(`cannot connect to ${url}`)))
    })
  }

  send(method: string, params: object = {}, sessionId?: string): Promise<any> {
    const id = ++this.id
    this.ws.send(JSON.stringify({ id, method, params, sessionId }))
    return new Promise((ok, fail) => this.pending.set(id, { ok, fail }))
  }

  once(method: string, sessionId: string, timeoutMs = 15000): Promise<any> {
    return new Promise((ok, fail) => {
      const set = this.listeners.get(method) ?? new Set()
      this.listeners.set(method, set)
      const timer = setTimeout(() => {
        set.delete(fn)
        fail(new Error(`timeout waiting for ${method}`))
      }, timeoutMs)
      const fn: Listener = (params, sid) => {
        if (sid !== sessionId) return
        clearTimeout(timer)
        set.delete(fn)
        ok(params)
      }
      set.add(fn)
    })
  }

  close() {
    this.ws.close()
  }
}

class Tab {
  private cdp: Cdp
  private session: string
  private origin: string

  constructor(cdp: Cdp, session: string, origin: string) {
    this.cdp = cdp
    this.session = session
    this.origin = origin
  }

  static async open(cdp: Cdp, origin: string): Promise<Tab> {
    const { targetId } = await cdp.send('Target.createTarget', { url: 'about:blank' })
    const { sessionId } = await cdp.send('Target.attachToTarget', { targetId, flatten: true })
    const tab = new Tab(cdp, sessionId, origin)
    await tab.send('Page.enable')
    await tab.send('Runtime.enable')
    return tab
  }

  send(method: string, params: object = {}) {
    return this.cdp.send(method, params, this.session)
  }

  async setView(view: { width: number; height: number; mobile: boolean }, scheme: 'light' | 'dark') {
    await this.send('Emulation.setDeviceMetricsOverride', { ...view, deviceScaleFactor: 1 })
    await this.send('Emulation.setEmulatedMedia', {
      features: [
        { name: 'prefers-color-scheme', value: scheme },
        { name: 'prefers-reduced-motion', value: 'reduce' },
      ],
    })
  }

  /** Opens a page (path without the base) and waits until Vue has mounted the layout. */
  async go(path: string) {
    const loaded = this.cdp.once('Page.loadEventFired', this.session)
    await this.send('Page.navigate', { url: `${this.origin}${BASE}${path}` })
    await loaded
    try {
      await this.waitFor(`!!document.querySelector('#app .Layout') && document.fonts.status === 'loaded'`)
    } catch (e) {
      const state = await this.eval(`location.href + ' ' + document.querySelector('#app')?.outerHTML.slice(0, 300)`)
      throw new Error(`${(e as Error).message}\npage state: ${state}`)
    }
  }

  async eval<T = any>(expression: string): Promise<T> {
    const { result, exceptionDetails } = await this.send('Runtime.evaluate', {
      expression,
      awaitPromise: true,
      returnByValue: true,
    })
    if (exceptionDetails) throw new Error(`${expression}\n${JSON.stringify(exceptionDetails.exception?.description)}`)
    return result.value as T
  }

  async waitFor(condition: string, timeoutMs = 10000) {
    const end = Date.now() + timeoutMs
    while (Date.now() < end) {
      if (await this.eval<boolean>(`Boolean(${condition})`)) return
      await new Promise((r) => setTimeout(r, 50))
    }
    throw new Error(`timeout waiting for: ${condition}`)
  }

  async key(key: string, code: string, modifiers = 0) {
    const text = !modifiers && key.length === 1 ? key : undefined
    await this.send('Input.dispatchKeyEvent', { type: 'keyDown', key, code, modifiers, text })
    await this.send('Input.dispatchKeyEvent', { type: 'keyUp', key, code, modifiers })
  }

  async type(text: string) {
    await this.send('Input.insertText', { text })
  }

  /** Saves a screenshot of the viewport if UI_SCREENSHOTS is set. */
  async shot(name: string) {
    const dir = process.env.UI_SCREENSHOTS
    if (!dir) return
    mkdirSync(dir, { recursive: true })
    const { data } = await this.send('Page.captureScreenshot', { format: 'png' })
    writeFileSync(join(dir, `${name}.png`), Buffer.from(data, 'base64'))
  }

  async click(selector: string) {
    await this.eval(`document.querySelector(${JSON.stringify(selector)}).click()`)
  }
}

// --------------------------------------------------------------------------
// In-page helpers
// --------------------------------------------------------------------------

const visible = (selector: string) => `(() => {
  const el = document.querySelector(${JSON.stringify(selector)})
  if (!el) return false
  const r = el.getBoundingClientRect(), s = getComputedStyle(el)
  return r.width > 0 && r.height > 0 && s.visibility !== 'hidden' && s.display !== 'none'
    && r.right > 0 && r.left < innerWidth
})()`

// WCAG 2.2 contrast of each visible text node against the background behind it.
// Normal text needs 4.5:1. Large text (24px, or 18.66px bold) needs 3:1 (SC 1.4.3).
// Semi-transparent colors are blended over the backgrounds of the ancestors.
const CONTRAST_SCAN = `(() => {
  const parse = (c) => {
    const m = c.match(/rgba?\\(([^)]+)\\)/)
    if (!m) return null
    const p = m[1].split(/[ ,\\/]+/).filter(Boolean).map(Number)
    return { r: p[0], g: p[1], b: p[2], a: p.length > 3 ? p[3] : 1 }
  }
  const over = (top, under) => ({
    r: top.r * top.a + under.r * (1 - top.a),
    g: top.g * top.a + under.g * (1 - top.a),
    b: top.b * top.a + under.b * (1 - top.a),
    a: 1,
  })
  const bgOf = (el) => {
    const layers = []
    for (let e = el; e; e = e.parentElement) {
      const c = parse(getComputedStyle(e).backgroundColor)
      if (c && c.a > 0) { layers.push(c); if (c.a >= 1) break }
    }
    let bg = { r: 255, g: 255, b: 255, a: 1 }
    if (document.documentElement.classList.contains('dark')) bg = { r: 0, g: 0, b: 0, a: 1 }
    for (const layer of layers.reverse()) bg = over(layer, bg)
    return bg
  }
  const lum = ({ r, g, b }) => {
    const f = (v) => { v /= 255; return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4 }
    return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b)
  }
  const ratio = (a, b) => { const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p); return (x + 0.05) / (y + 0.05) }
  const failures = []
  const seen = new Set()
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
  let checked = 0
  for (let n = walker.nextNode(); n; n = walker.nextNode()) {
    if (!n.textContent.trim()) continue
    const el = n.parentElement
    if (!el || el.closest('[aria-hidden="true"], .visually-hidden, script, style, noscript')) continue
    const s = getComputedStyle(el)
    if (s.visibility === 'hidden' || s.display === 'none' || Number(s.opacity) === 0) continue
    const r = el.getBoundingClientRect()
    if (r.width === 0 || r.height === 0 || r.right < 0 || r.left > innerWidth) continue
    // Disabled controls and placeholder-like hints are exempt (SC 1.4.3 exceptions).
    if (el.closest('[disabled]')) continue
    let fg = parse(s.color)
    if (!fg) continue
    const bg = bgOf(el)
    if (fg.a < 1) fg = over(fg, bg)
    const size = parseFloat(s.fontSize)
    const bold = Number(s.fontWeight) >= 700
    const large = size >= 24 || (bold && size >= 18.66)
    const need = large ? 3 : 4.5
    const got = ratio(fg, bg)
    checked++
    if (got + 0.005 < need) {
      const where = (el.closest('[class]')?.className || el.tagName).toString().split(' ').slice(0, 3).join('.')
      const key = where + '|' + s.color + '|' + s.backgroundColor
      if (seen.has(key)) continue
      seen.add(key)
      failures.push(got.toFixed(2) + ' < ' + need + '  ' + where + '  "' + n.textContent.trim().slice(0, 30) + '"  ' + s.color)
    }
  }
  return { checked, failures }
})()`

// --------------------------------------------------------------------------
// Tests
// --------------------------------------------------------------------------

let server: Server
let origin: string
let chrome: ChildProcess
let cdp: Cdp
let profile: string

before(async () => {
  assert.ok(existsSync(join(DIST, 'index.html')), 'no build output: run npm run build first')
  ;({ server, origin } = await serve())
  profile = mkdtempSync(join(tmpdir(), 'gcr-ui-'))
  const launched = await launchChrome(profile)
  chrome = launched.proc
  cdp = await Cdp.connect(launched.wsUrl)
})

after(() => {
  cdp?.close()
  chrome?.kill()
  server?.close()
  // Chrome can hold the profile for a moment after kill.
  setTimeout(() => rmSync(profile, { recursive: true, force: true }), 500).unref()
})

// Sidebar groups in NAV order (config.ts). A group shows when one of its pages is written.
const GROUPS: [folder: string, text: string][] = [
  ['syntax/', 'Syntax'],
  ['builtins/', 'Built-ins'],
  ['helpers/', 'Core helper packages'],
  ['toolchain/', 'Toolchain and modules'],
]
const DOCS = fileURLToPath(new URL('../', import.meta.url))
const written = (folder: string) => existsSync(join(DOCS, folder)) && readdirSync(join(DOCS, folder)).some((f) => f.endsWith('.md'))
const contentPages = (folder: string) =>
  existsSync(join(DOCS, folder)) ? readdirSync(join(DOCS, folder)).filter((f) => f.endsWith('.md')).map((f) => folder + f.slice(0, -3)) : []

test('desktop: sidebar groups expand and collapse', async () => {
  const tab = await Tab.open(cdp, origin)
  await tab.setView(DESKTOP, 'light')
  await tab.go('syntax/slices')
  assert.ok(await tab.eval(visible('.VPSidebar')), 'sidebar is visible')
  const groups = await tab.eval<string[]>(
    `[...document.querySelectorAll('.VPSidebar .VPSidebarItem.level-0 > .item .text')].map(e => e.textContent.trim())`,
  )
  assert.deepEqual(groups, [...GROUPS.filter(([f]) => written(f)).map(([, t]) => t), 'Reference'])
  const active = await tab.eval<string>(`document.querySelector('.VPSidebar .is-active .text')?.textContent.trim()`)
  assert.equal(active, 'Slices', 'the current page is marked in the sidebar')
  await tab.shot('desktop-light-slices')
  // Collapse and expand the first group with its caret.
  const group = `document.querySelector('.VPSidebar .VPSidebarItem.level-0')`
  await tab.eval(`${group}.querySelector('.caret').click()`)
  await tab.waitFor(`${group}.classList.contains('collapsed')`)
  await tab.eval(`${group}.querySelector('.caret').click()`)
  await tab.waitFor(`!${group}.classList.contains('collapsed')`)
})

test('desktop: sidebar labels are not cut off at any desktop width', async () => {
  const tab = await Tab.open(cdp, origin)
  for (const width of [960, 1280, 1440, 1600, 1920]) {
    await tab.setView({ ...DESKTOP, width }, 'light')
    await tab.go('syntax/slices')
    const clipped = await tab.eval<string[]>(`[...document.querySelectorAll('.VPSidebar .text')]
      .filter(e => e.scrollWidth > e.clientWidth + 1 || e.getBoundingClientRect().right > document.querySelector('.VPSidebar').getBoundingClientRect().right + 1)
      .map(e => e.textContent.trim())`)
    assert.deepEqual(clipped, [], `${width}px: sidebar labels are cut off`)
  }
})

test('desktop: "On this page" lists every entry heading', async () => {
  const tab = await Tab.open(cdp, origin)
  await tab.setView(DESKTOP, 'light')
  const pages = GROUPS.flatMap(([f]) => contentPages(f))
  assert.ok(pages.length > 0, 'content pages exist')
  for (const page of pages) {
    await tab.go(page)
    await tab.waitFor(`document.querySelectorAll('.VPDocAsideOutline .outline-link').length > 0`)
    const outline = await tab.eval<string[]>(
      `[...document.querySelectorAll('.VPDocAsideOutline .outline-link')].map(a => a.getAttribute('href'))`,
    )
    const headings = await tab.eval<string[]>(`[...document.querySelectorAll('.vp-doc h2[id]')].map(h => '#' + h.id)`)
    assert.ok(headings.length > 5, `${page} has entries`)
    assert.deepEqual(outline, headings, `${page}: outline matches the h2 entries`)
    assert.ok(await tab.eval(visible('.VPDocAsideOutline')), `${page}: outline is visible`)
  }
})

test('desktop: search opens with "/" and Ctrl+K and finds entries', async () => {
  const tab = await Tab.open(cdp, origin)
  await tab.setView(DESKTOP, 'light')
  await tab.go('syntax/slices')
  assert.ok(await tab.eval(visible('.VPNavBarSearch button')), 'search button is visible in the top bar')

  await tab.key('/', 'Slash')
  await tab.waitFor(`document.querySelector('.VPLocalSearchBox input') === document.activeElement`)
  await tab.type('<-')
  await tab.waitFor(`document.querySelectorAll('.VPLocalSearchBox .result').length > 0`)
  await tab.shot('desktop-light-search')
  const first = await tab.eval<string[]>(
    `[...document.querySelectorAll('.VPLocalSearchBox .result')].slice(0, 3).map(a => a.getAttribute('href'))`,
  )
  assert.ok(
    first.some((h) => h.endsWith(SEARCH_RECEIVE)),
    `"<-" finds the receive operator in the first three results: ${first}`,
  )
  await tab.key('Escape', 'Escape')
  await tab.waitFor(`!document.querySelector('.VPLocalSearchBox')`)

  await tab.key('k', 'KeyK', 2 /* Ctrl */)
  await tab.waitFor(`document.querySelector('.VPLocalSearchBox input') === document.activeElement`)
  await tab.key('Escape', 'Escape')
})

test('code blocks: "Copy" and "Copy as program" (SPEC.md section 8.4)', async () => {
  const tab = await Tab.open(cdp, origin)
  await tab.setView(DESKTOP, 'light')
  await tab.go('syntax/slices')
  const counts = await tab.eval<{ body: number; program: number; copy: number; blocks: number }>(`({
    body: document.querySelectorAll('div[data-snippet="body"]').length,
    program: document.querySelectorAll('div[data-snippet="body"] > button.copy-program').length,
    copy: document.querySelectorAll('.vp-doc div[class*="language-"] > button.copy').length,
    blocks: document.querySelectorAll('.vp-doc div[class*="language-"]').length,
  })`)
  assert.ok(counts.body > 0, 'the page has go body blocks')
  assert.equal(counts.program, counts.body, 'each go body block has a "Copy as program" button')
  assert.equal(counts.copy, counts.blocks, 'each code block has a "Copy" button')
  assert.equal(await tab.eval(`document.querySelectorAll('div[data-snippet="file"] > button.copy-program').length`), 0)
  // Capture the clipboard text and click the first program button.
  await tab.eval(`window.__copied = null; navigator.clipboard.writeText = (t) => { window.__copied = t; return Promise.resolve() }`)
  await tab.click('div[data-snippet="body"] > button.copy-program')
  await tab.waitFor(`window.__copied !== null`)
  const program = await tab.eval<string>(`window.__copied`)
  const imports = await tab.eval<string>(`document.querySelector('div[data-snippet="body"]').dataset.imports`)
  assert.match(program, /^package main\n\n/)
  for (const imp of imports.split(',').filter(Boolean)) assert.ok(program.includes(`"${imp}"`), `imports ${imp}`)
  assert.match(program, /\nfunc main\(\) \{\n\t[^\n]/)
  assert.ok(program.endsWith('\n}\n'))
})

test('page keys: "," opens the previous page and "." the next page', async () => {
  const tab = await Tab.open(cdp, origin)
  await tab.setView(DESKTOP, 'light')
  const path = `location.pathname.replace(${JSON.stringify(BASE)}, '/')`
  // The heading anchor adds a zero-width space to the h1 text.
  const h1 = `document.querySelector('.vp-doc h1')?.textContent.replace(/\\u200b/g, '').trim()`
  await tab.go('syntax/slices')
  const links = await tab.eval<string[]>(
    `[...document.querySelectorAll('.VPSidebar a.link')].map(a => a.pathname.replace(${JSON.stringify(BASE)}, '/'))`,
  )
  assert.ok(links.length >= 2, 'the sidebar has at least two pages')
  const [first, second] = links
  await tab.go(first.slice(1))
  await tab.key('.', 'Period')
  await tab.waitFor(`${path} === ${JSON.stringify(second)}`)
  await tab.key(',', 'Comma')
  await tab.waitFor(`${path} === ${JSON.stringify(first)} && !!${h1}`)
  // The first page goes back to the home page; the home page has no previous page.
  await tab.key(',', 'Comma')
  await tab.waitFor(`${path} === '/'`)
  await tab.key(',', 'Comma')
  await new Promise((r) => setTimeout(r, 300))
  assert.equal(await tab.eval(path), '/')
  // A key typed into a field stays in the field.
  await tab.go('stdlib')
  await tab.eval(`document.querySelector('#stdlib-filter-input').focus()`)
  await tab.key('.', 'Period')
  await new Promise((r) => setTimeout(r, 300))
  assert.equal(await tab.eval(path), '/stdlib')
  assert.equal(await tab.eval(`document.querySelector('#stdlib-filter-input').value`), '.')
})

test('themes: light and dark follow the system and the switch', async () => {
  const tab = await Tab.open(cdp, origin)
  await tab.setView(DESKTOP, 'dark')
  await tab.eval(`localStorage.removeItem('vitepress-theme-appearance')`).catch(() => {})
  await tab.go('syntax/slices')
  await tab.eval(`localStorage.removeItem('vitepress-theme-appearance')`)
  await tab.go('syntax/slices')
  assert.equal(await tab.eval(`document.documentElement.classList.contains('dark')`), true, 'dark system theme')
  await tab.shot('desktop-dark-slices')
  await tab.click('.VPNavBarAppearance .VPSwitchAppearance')
  await tab.waitFor(`!document.documentElement.classList.contains('dark')`)
  await tab.eval(`localStorage.removeItem('vitepress-theme-appearance')`)
  await tab.setView(DESKTOP, 'light')
  await tab.go('syntax/slices')
  assert.equal(await tab.eval(`document.documentElement.classList.contains('dark')`), false, 'light system theme')
})

test('phone: sidebar becomes a menu, tables scroll in their own container', async () => {
  const tab = await Tab.open(cdp, origin)
  await tab.setView(PHONE, 'light')
  for (const page of [...GROUPS.flatMap(([f]) => contentPages(f)), 'stdlib', 'symbols']) {
    await tab.go(page)
    const overflow = await tab.eval<number>(`document.documentElement.scrollWidth - innerWidth`)
    assert.ok(overflow <= 0, `${page}: the page does not scroll sideways (${overflow}px)`)
    const tables = await tab.eval<{ wide: number; scrolls: number }>(`(() => {
      const t = [...document.querySelectorAll('.vp-doc table')]
      const wide = t.filter(e => e.scrollWidth > e.clientWidth + 1)
      return { wide: wide.length, scrolls: wide.filter(e => ['auto', 'scroll'].includes(getComputedStyle(e).overflowX)).length }
    })()`)
    assert.equal(tables.scrolls, tables.wide, `${page}: each wide table scrolls inside its own container`)
  }
  await tab.go('syntax/slices')
  assert.equal(await tab.eval(visible('.VPSidebar')), false, 'sidebar is hidden on a phone')
  assert.equal(await tab.eval(visible('.VPDocAsideOutline')), false, 'right outline is hidden on a phone')
  await tab.shot('phone-light-slices')
  await tab.click('.VPLocalNav .menu')
  await tab.waitFor(visible('.VPSidebar'))
  await tab.shot('phone-light-menu')
  assert.ok(await tab.eval(visible('.VPLocalNav .VPLocalNavOutlineDropdown button')), 'phone has an "On this page" menu')
  await tab.click('.VPNavBarHamburger')
  await tab.waitFor(visible('.VPNavScreen'))
})

test('stdlib index: filter field filters rows as the reader types', async () => {
  const tab = await Tab.open(cdp, origin)
  await tab.setView(DESKTOP, 'light')
  await tab.go('stdlib')
  await tab.waitFor(`document.querySelector('#stdlib-filter-input')`)
  const rows = `[...document.querySelectorAll('.vp-doc table tbody tr')]`
  const total = await tab.eval<number>(`${rows}.length`)
  assert.ok(total >= 180, `every standard library package is listed (${total})`)
  await tab.eval(`document.querySelector('#stdlib-filter-input').focus()`)
  await tab.type('tabwriter')
  await tab.waitFor(`${rows}.filter(r => r.style.display !== 'none').length < 5`)
  const shown = await tab.eval<string[]>(
    `${rows}.filter(r => r.style.display !== 'none').map(r => r.querySelector('td').textContent.trim())`,
  )
  assert.deepEqual(shown, ['text/tabwriter'])
  assert.equal(await tab.eval<string>(`document.querySelector('.stdlib-filter .count').textContent`), `1 of ${total}`)
  await tab.shot('desktop-light-stdlib-filtered')
  const link = await tab.eval<string>(`document.querySelector('.vp-doc table tbody tr td a').href`)
  assert.equal(link, 'https://pkg.go.dev/bytes')
})

test('404 page has a search box that opens search', async () => {
  const tab = await Tab.open(cdp, origin)
  await tab.setView(DESKTOP, 'light')
  await tab.go('no/such-page')
  await tab.waitFor(`document.querySelector('#not-found-search')`)
  assert.equal(await tab.eval(`document.querySelector('#not-found-search').value`), 'such page')
  await tab.click('.not-found button[type=submit]')
  await tab.waitFor(`document.querySelector('.VPLocalSearchBox input')?.value === 'such page'`)
})

for (const scheme of ['light', 'dark'] as const) {
  for (const view of [DESKTOP, PHONE]) {
    test(`contrast (WCAG 2.2 AA): ${scheme}, ${view.width}px`, async () => {
      const tab = await Tab.open(cdp, origin)
      await tab.setView(view, scheme)
      const problems: string[] = []
      const pages = builtPages()
      const sources = (readdirSync(DOCS, { recursive: true }) as string[]).filter((f) => f.endsWith('.md') && !f.startsWith('.vitepress'))
      assert.equal(pages.length, sources.length, `every page is built (${pages.length} of ${sources.length})`)
      for (const page of pages) {
        await tab.go(page)
        const dark = await tab.eval<boolean>(`document.documentElement.classList.contains('dark')`)
        assert.equal(dark, scheme === 'dark', `${page || 'home'} uses the ${scheme} theme`)
        const { checked, failures } = await tab.eval<{ checked: number; failures: string[] }>(CONTRAST_SCAN)
        assert.ok(checked > 5, `${page || 'home'}: text was found`)
        problems.push(...failures.map((f) => `/${page}: ${f}`))
      }
      assert.deepEqual(problems, [], `text below the AA contrast ratio:\n${problems.join('\n')}`)
    })
  }
}
