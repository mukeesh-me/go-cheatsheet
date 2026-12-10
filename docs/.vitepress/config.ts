import { existsSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { defineConfig, type DefaultTheme } from 'vitepress'
import { decorateFence } from './fence.ts'
import { miniSearchOptions, searchOptions } from './search.ts'

const docsDir = fileURLToPath(new URL('..', import.meta.url))

type Page = [text: string, link: string]
type Group = { text: string; pages?: Page[]; groups?: { text: string; pages: Page[] }[] }

// Every page of the site (SPEC.md section 7). A page appears in the sidebar and on the home
// grid only when its Markdown file exists, so the navigation never has dead links.
export const NAV: Group[] = [
  {
    text: 'Syntax',
    groups: [
      {
        text: 'Basics',
        pages: [
          ['Program structure', '/syntax/program-structure'],
          ['Names and keywords', '/syntax/names-and-keywords'],
          ['Literals', '/syntax/literals'],
          ['Constants', '/syntax/constants'],
          ['Variables and declarations', '/syntax/variables'],
          ['Types and conversions', '/syntax/types-and-conversions'],
          ['Operators', '/syntax/operators'],
        ],
      },
      {
        text: 'Data',
        pages: [
          ['Strings, bytes, and runes', '/syntax/strings-bytes-runes'],
          ['Arrays', '/syntax/arrays'],
          ['Slices', '/syntax/slices'],
          ['Maps', '/syntax/maps'],
          ['Structs', '/syntax/structs'],
          ['Pointers', '/syntax/pointers'],
        ],
      },
      {
        text: 'Control flow',
        pages: [
          ['Conditionals and switch', '/syntax/conditionals'],
          ['Loops', '/syntax/loops'],
          ['defer, panic, and recover', '/syntax/defer-panic-recover'],
        ],
      },
      {
        text: 'Functions and types',
        pages: [
          ['Functions', '/syntax/functions'],
          ['Methods', '/syntax/methods'],
          ['Interfaces', '/syntax/interfaces'],
          ['Generics', '/syntax/generics'],
          ['Errors', '/syntax/errors'],
        ],
      },
      {
        text: 'Concurrency',
        pages: [
          ['Goroutines and channels', '/syntax/goroutines-and-channels'],
          ['Synchronization', '/syntax/synchronization'],
        ],
      },
      {
        text: 'Packages',
        pages: [
          ['Packages and imports', '/syntax/packages-and-imports'],
          ['Reflection and unsafe', '/syntax/reflection-and-unsafe'],
        ],
      },
    ],
  },
  {
    text: 'Built-ins',
    pages: [
      ['Built-in functions', '/builtins/functions'],
      ['Predeclared types', '/builtins/types'],
      ['Predeclared constants and nil', '/builtins/constants'],
      ['Package unsafe', '/builtins/unsafe'],
      ['Zero values', '/builtins/zero-values'],
      ['A to Z', '/builtins/a-to-z'],
    ],
  },
  {
    text: 'Core helper packages',
    pages: [
      ['fmt verbs and printing', '/helpers/fmt'],
      ['strings', '/helpers/strings'],
      ['strconv', '/helpers/strconv'],
      ['slices', '/helpers/slices'],
      ['maps', '/helpers/maps'],
      ['errors and cmp', '/helpers/errors-and-cmp'],
    ],
  },
  {
    text: 'Toolchain and modules',
    pages: [
      ['go command', '/toolchain/go-command'],
      ['go.mod', '/toolchain/go-mod'],
      ['go.work', '/toolchain/go-work'],
      ['Build constraints and directives', '/toolchain/build-constraints'],
      ['Testing', '/toolchain/testing'],
      ['Environment variables', '/toolchain/environment'],
      ['Conventions', '/toolchain/conventions'],
    ],
  },
  {
    text: 'Reference',
    pages: [
      ['Standard library index', '/stdlib'],
      ['Symbol and keyword index', '/symbols'],
      ['Coverage report', '/coverage'],
    ],
  },
]

const exists = ([, link]: Page) => existsSync(`${docsDir}${link.slice(1)}.md`)
const items = (pages: Page[] = []): DefaultTheme.SidebarItem[] =>
  pages.filter(exists).map(([text, link]) => ({ text, link }))

function sidebar(): DefaultTheme.SidebarItem[] {
  return NAV.map((group) => ({
    text: group.text,
    collapsed: false,
    items: [
      ...items(group.pages),
      ...(group.groups ?? [])
        .map((sub) => ({ text: sub.text, collapsed: false, items: items(sub.pages) }))
        .filter((sub) => sub.items.length > 0),
    ],
  })).filter((group) => group.items.length > 0)
}

export default defineConfig({
  title: 'Go Core Reference',
  description: 'Every syntax form, built-in, and core helper of Go 1.27 on dense lookup pages.',
  lang: 'en',
  // Project site: /<repository-name>/. User site or custom domain: /. Set by validate.yml.
  base: process.env.VITEPRESS_BASE || '/',
  cleanUrls: true,
  lastUpdated: false,
  // The default dead-link check stays on. Do not set ignoreDeadLinks.

  markdown: {
    // Shiki has no grammar for go.mod files. Go highlighting fits their comments and strings.
    languageAlias: { gomod: 'go' },
    // High-contrast themes: the token colors of github-light and github-dark are below
    // WCAG AA on the code block background (see ui.test.ts).
    theme: { light: 'github-light-high-contrast', dark: 'github-dark-high-contrast' },
    config(md) {
      // Inline code such as `map[K]V{}` or `{{` must not be read as a Vue interpolation.
      // VitePress marks code blocks v-pre; do the same for inline code.
      const inline = md.renderer.rules.code_inline!
      md.renderer.rules.code_inline = (...args) => inline(...args).replace(/^<code/, '<code v-pre')
      // Keep the snippet format ("go body imports=fmt") in the HTML for "Copy as program".
      const fence = md.renderer.rules.fence!
      md.renderer.rules.fence = (tokens, idx, ...rest) =>
        decorateFence(fence(tokens, idx, ...rest), tokens[idx].info)
    },
  },

  themeConfig: {
    sidebar: sidebar(),
    outline: { level: 2, label: 'On this page' },
    search: {
      provider: 'local',
      options: {
        detailedView: true,
        // Custom tokenizer keeps operators such as := and <- searchable.
        miniSearch: { options: miniSearchOptions, searchOptions },
      },
    },
    docFooter: { prev: false, next: false },
    notFound: {
      title: 'Page not found',
      quote: 'Search for the construct below.',
      linkText: 'Go to the home page',
    },
  },
})
