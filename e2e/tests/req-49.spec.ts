import { expect, test, type APIRequestContext } from '@playwright/test'
import { email, login, uniqueDate } from './helpers'

type Crew = { worker: string; hours: number }

/** Logs in as the field user and creates an empty report of its own on a unique date; returns its id. */
async function newReport(request: APIRequestContext): Promise<number> {
  const res = await request.post('/api/login', {
    data: { email: email('field'), password: process.env.E2E_PASSWORD || '' },
  })
  expect(res.ok(), await res.text()).toBe(true)
  const created = await request.post('/api/reports', { data: { jobId: 'J-24001', businessDate: uniqueDate() } })
  expect(created.status(), await created.text()).toBe(201)
  return ((await created.json()) as { id: number }).id
}

async function readCrew(request: APIRequestContext, id: number): Promise<Crew[]> {
  const res = await request.get(`/api/reports/${id}`)
  expect(res.ok(), await res.text()).toBe(true)
  return ((await res.json()) as { crew: Crew[] }).crew
}

test('AC-1 单人单日工时为 24 时保存成功', async ({ request }) => {
  const id = await newReport(request)
  const res = await request.put(`/api/reports/${id}/crew`, {
    data: { crew: [{ worker: '工时上限工人', hours: 24 }, { worker: '普通工人', hours: 8 }] },
  })
  expect(res.status(), await res.text()).toBe(200)

  const crew = await readCrew(request, id)
  expect(crew.find((c) => c.worker === '工时上限工人')?.hours).toBe(24)
})

test('AC-2 单人单日工时超过 24 时拒绝保存', async ({ request }) => {
  const id = await newReport(request)
  const before = [{ worker: '原有工人', hours: 8 }]
  const seeded = await request.put(`/api/reports/${id}/crew`, { data: { crew: before } })
  expect(seeded.status(), await seeded.text()).toBe(200)
  const beforeRead = await readCrew(request, id)

  const res = await request.put(`/api/reports/${id}/crew`, {
    data: { crew: [{ worker: '原有工人', hours: 8 }, { worker: '超时工人', hours: 24.01 }] },
  })
  expect(res.status(), await res.text()).toBe(422)
  const body = (await res.json()) as { error: { code: string } }
  expect(body.error.code).toBe('hours_exceed_day')

  // The stored report is unchanged by the rejected save.
  expect(await readCrew(request, id)).toEqual(beforeRead)
})

test('AC-3 详情页显示中文提示而不是错误码', async ({ page, request }) => {
  const id = await newReport(request)
  await login(page, 'field')
  await page.goto(`/reports/${id}`)

  // Mock the save request: the server answers 422 hours_exceed_day.
  await page.route(`**/api/reports/${id}/crew`, async (route) => {
    if (route.request().method() !== 'PUT') return route.fallback()
    await route.fulfill({
      status: 422,
      contentType: 'application/json',
      body: JSON.stringify({ error: { code: 'hours_exceed_day', message: 'hours_exceed_day' } }),
    })
  })

  const crew = page.getByRole('form', { name: '编辑工时' })
  await crew.getByRole('button', { name: '添加工人' }).click()
  await crew.getByLabel('第 1 行工人').fill('超时工人')
  await crew.getByLabel('第 1 行工时').fill('24.01')
  await crew.getByRole('button', { name: '保存工时' }).click()

  await expect(page.getByText('单人单日工时不能超过 24 小时')).toBeVisible()
  await expect(page.getByText('hours_exceed_day')).toHaveCount(0)
})
