// Page keys: "," opens the previous page and "." opens the next page.
//
// The order is the home page, then the sidebar from top to bottom. The keys do nothing while
// the reader types in a field (search box, stdlib filter), with Ctrl, Alt, or Meta held, or on
// a page that is not in the sidebar (404).

type SidebarItem = { link?: string; items?: SidebarItem[] }

export const PREVIOUS_KEY = ','
export const NEXT_KEY = '.'

/** Page paths in reading order: "/" first, then each sidebar link, depth first. */
export function pageOrder(sidebar: SidebarItem[]): string[] {
  const order = ['/']
  const walk = (items: SidebarItem[]) => {
    for (const item of items) {
      if (item.link) {
        const path = normalizePath(item.link, '/')
        if (!order.includes(path)) order.push(path)
      }
      if (item.items) walk(item.items)
    }
  }
  walk(sidebar)
  return order
}

/** "/base/syntax/loops.html" -> "/syntax/loops"; "/base/" and "/base/index.html" -> "/". */
export function normalizePath(pathname: string, base: string): string {
  let path = pathname.startsWith(base) ? '/' + pathname.slice(base.length) : pathname
  path = path.replace(/\.html$/, '').replace(/(^|\/)index$/, '/')
  if (path.length > 1) path = path.replace(/\/$/, '')
  return path || '/'
}

/** The page before (step -1) or after (step 1) the current one, or null at either end. */
export function neighbour(order: string[], current: string, step: -1 | 1): string | null {
  const i = order.indexOf(current)
  if (i < 0) return null
  return order[i + step] ?? null
}

/** True if the key press goes into a text field, so it must not change the page. */
export function isTypingTarget(el: { tagName?: string; isContentEditable?: boolean } | null): boolean {
  if (!el) return false
  return el.isContentEditable === true || ['INPUT', 'TEXTAREA', 'SELECT'].includes(el.tagName ?? '')
}

export function installPageKeys(options: {
  base: () => string
  sidebar: () => SidebarItem[]
  go: (href: string) => void
}): void {
  window.addEventListener('keydown', (event) => {
    if (event.key !== PREVIOUS_KEY && event.key !== NEXT_KEY) return
    if (event.ctrlKey || event.altKey || event.metaKey || event.repeat || event.defaultPrevented) return
    if (isTypingTarget(event.target as HTMLElement | null)) return
    if (document.querySelector('.VPLocalSearchBox')) return

    const base = options.base()
    const current = normalizePath(location.pathname, base)
    const target = neighbour(pageOrder(options.sidebar()), current, event.key === NEXT_KEY ? 1 : -1)
    if (!target) return
    event.preventDefault()
    options.go(base.replace(/\/$/, '') + target)
  })
}
