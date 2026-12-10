import { readFileSync, readdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect, test } from '@playwright/test'

// REQ-79 is a daily-package change (a new ErrUnknownWorker error and a new
// Report.HoursOfChecked method) plus a new docs/api.md error-table row. These acceptance
// tests verify it at the source/docs level: the required symbols exist, the AC-named Go
// tests are present, and the error code is documented. The runtime behavior (the returned
// value / error) is exercised by the daily package's own Go unit tests, which the `go` CI
// job runs (`go test ./api/... ./daily/...`).
const repoRoot = join(dirname(fileURLToPath(import.meta.url)), '..', '..')

/** Reads every .go file under <dir>/ and returns their concatenated source. */
function readGoDir(dir: string): string {
  return readdirSync(join(repoRoot, dir))
    .filter((f) => f.endsWith('.go'))
    .map((f) => readFileSync(join(repoRoot, dir, f), 'utf8'))
    .join('\n')
}

function readRepoFile(rel: string): string {
  return readFileSync(join(repoRoot, rel), 'utf8')
}

/** Returns the body (text between the outer braces) of a Go func or method named `name`. */
function goFuncBody(src: string, name: string): string {
  const method = src.indexOf(`) ${name}(`)
  const fn = src.indexOf(`func ${name}(`)
  const at = method >= 0 ? method : fn
  if (at < 0) return ''
  const open = src.indexOf('{', at)
  if (open < 0) return ''
  let depth = 0
  for (let i = open; i < src.length; i++) {
    if (src[i] === '{') depth++
    else if (src[i] === '}') {
      depth--
      if (depth === 0) return src.slice(open + 1, i)
    }
  }
  return ''
}

test('AC-1 HoursOfChecked 对已登记工人返回其工时且错误为 nil', () => {
  const dailySrc = readGoDir('daily')

  const method = goFuncBody(dailySrc, 'HoursOfChecked')
  expect(method).not.toBe('')
  // For a registered worker the method returns the hours together with a nil error.
  expect(method).toMatch(/return\s+.+,\s*nil/)

  const ac1 = goFuncBody(dailySrc, 'TestHoursOfChecked_AC1')
  expect(ac1).not.toBe('')
  // AC-1 pass line: querying 丙 among {甲:8, 乙:0, 丙:4.5} returns 4.5.
  expect(ac1).toContain('4.5')
})

test('AC-2 HoursOfChecked 对未登记工人返回 ErrUnknownWorker', () => {
  const dailySrc = readGoDir('daily')

  expect(dailySrc).toContain('ErrUnknownWorker =')

  const method = goFuncBody(dailySrc, 'HoursOfChecked')
  expect(method).not.toBe('')
  // For a missing worker the method returns the sentinel error ErrUnknownWorker.
  expect(method).toContain('ErrUnknownWorker')

  const ac2 = goFuncBody(dailySrc, 'TestHoursOfChecked_AC2')
  expect(ac2).not.toBe('')
  // AC-2 pass line.
  expect(ac2).toContain('errors.Is(err, ErrUnknownWorker)')
})

test('AC-3 docs/api.md 错误码表包含 unknown_worker 一行', () => {
  const apiMd = readRepoFile('docs/api.md')
  const row = apiMd.split('\n').find((line) => line.includes('`unknown_worker`'))
  expect(row).toBeDefined()
  expect(row).toContain('404')
  expect(row).toContain('`daily.ErrUnknownWorker`')
})
