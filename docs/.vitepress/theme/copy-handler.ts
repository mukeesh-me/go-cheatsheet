// "Copy as program" for "go body" snippets (SPEC.md section 8.4).
//
// The default VitePress copy button stays as the "Copy" button: it copies the snippet as shown.
// fence.ts adds a second button to each "go body" block. This handler builds a complete
// program from the body and the imports of the fence, so the reader can paste it into main.go.

/** Wrap snippet body lines in package main and func main. The result is gofmt-formatted. */
export function bodyToProgram(body: string, imports: string[]): string {
  const lines = body.replace(/\n+$/, '').split('\n')
  const sorted = [...new Set(imports)].sort()
  let head = 'package main\n\n'
  if (sorted.length === 1) head += `import "${sorted[0]}"\n\n`
  else if (sorted.length > 1) head += `import (\n${sorted.map((p) => `\t"${p}"\n`).join('')})\n\n`
  const inner = lines.map((l) => (l.trim() === '' ? '' : `\t${l}`)).join('\n')
  return `${head}func main() {\n${inner}\n}\n`
}

async function writeClipboard(text: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(text)
  } catch {
    const el = document.createElement('textarea')
    el.value = text
    el.setAttribute('readonly', '')
    el.style.position = 'absolute'
    el.style.left = '-9999px'
    document.body.appendChild(el)
    el.select()
    document.execCommand('copy')
    el.remove()
  }
}

const timers = new WeakMap<Element, ReturnType<typeof setTimeout>>()

export function installProgramCopyHandler(): void {
  window.addEventListener('click', (event) => {
    const button = event.target as HTMLElement | null
    if (!button?.matches?.('div[data-snippet="body"] > button.copy-program')) return
    const block = button.parentElement!
    const pre = block.querySelector('pre')
    if (!pre) return
    const lines = [...pre.querySelectorAll('span.line')].map((l) => l.textContent ?? '')
    const imports = (block.dataset.imports ?? '').split(',').filter(Boolean)
    writeClipboard(bodyToProgram(lines.join('\n'), imports)).then(() => {
      button.classList.add('copied')
      button.textContent = 'Copied'
      clearTimeout(timers.get(button))
      timers.set(
        button,
        setTimeout(() => {
          button.classList.remove('copied')
          button.textContent = 'Copy as program'
          button.blur()
        }, 2000),
      )
    })
  })
}
