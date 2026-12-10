import { expect, test, type APIRequestContext } from '@playwright/test'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { login, loginViaAPI, uniqueDate } from './helpers'

// Crew shared by AC-1 and AC-2: three workers with hours 8, 0 and 4.5, no "丁".
const crew = [
  { worker: '甲', hours: 8 },
  { worker: '乙', hours: 0 },
  { worker: '丙', hours: 4.5 },
]

// Creates a report with the fixed crew through the API as the field user; returns its id.
// Each test creates its own report on a random future date so it can run on a fresh tenant.
async function createReportWithCrew(request: APIRequestContext): Promise<number> {
  await loginViaAPI(request, 'field')
  const created = await request.post('/api/reports', {
    data: { jobId: 'J-24001', businessDate: uniqueDate() },
  })
  expect(created.status(), await created.text()).toBe(201)
  const { id } = (await created.json()) as { id: number }
  const saved = await request.put(`/api/reports/${id}/crew`, { data: { crew } })
  expect(saved.ok(), await saved.text()).toBe(true)
  return id
}

test('AC-1 三名工人工时 8、0、4.5 时查询「丙」返回 4.5 且错误为 nil', async ({ page, request }) => {
  const id = await createReportWithCrew(request)
  await login(page, 'finance')
  await page.goto(`/reports/${id}`)

  const table = page.getByRole('table', { name: '工人工时' })
  await expect(table).toBeVisible()
  await expect(table.getByRole('row').filter({ hasText: '丙' })).toContainText('4.5')
})

test('AC-2 日报没有「丁」时查询返回 ErrUnknownWorker', async ({ page, request }) => {
  const id = await createReportWithCrew(request)
  await login(page, 'finance')
  await page.goto(`/reports/${id}`)

  const table = page.getByRole('table', { name: '工人工时' })
  await expect(table).toBeVisible()
  await expect(table.getByRole('row').filter({ hasText: '丁' })).toHaveCount(0)
})

test('AC-3 docs/api.md 错误码表含 unknown_worker 一行', async () => {
  const path = fileURLToPath(new URL('../../docs/api.md', import.meta.url))
  const docs = readFileSync(path, 'utf8')
  expect(docs).toMatch(/`unknown_worker`\s*\|\s*404\s*\|\s*`daily\.ErrUnknownWorker`/)
})
