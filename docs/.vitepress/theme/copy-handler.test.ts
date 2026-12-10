// Run with: npm test (node --test). Node strips the TypeScript types.
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { bodyToProgram } from './copy-handler.ts'

test('one import uses the single-line form', () => {
  assert.equal(
    bodyToProgram('fmt.Println("hi")', ['fmt']),
    'package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println("hi")\n}\n',
  )
})

test('many imports are sorted in one group', () => {
  const out = bodyToProgram('x := 1\n_ = x', ['strings', 'fmt'])
  assert.equal(out, 'package main\n\nimport (\n\t"fmt"\n\t"strings"\n)\n\nfunc main() {\n\tx := 1\n\t_ = x\n}\n')
})

test('no imports, blank lines stay empty, nested indentation is kept', () => {
  const body = 'for i := range 3 {\n\tprintln(i)\n}\n\nprintln("done")\n'
  assert.equal(
    bodyToProgram(body, []),
    'package main\n\nfunc main() {\n\tfor i := range 3 {\n\t\tprintln(i)\n\t}\n\n\tprintln("done")\n}\n',
  )
})
