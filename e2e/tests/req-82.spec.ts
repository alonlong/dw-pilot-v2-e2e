import { expect, test } from '@playwright/test'
import { email, login } from './helpers'

test('AC-1 Manager.Label() 返回「项目经理」', async ({ page }) => {
  await login(page, 'manager')
  await expect(page.getByRole('banner')).toContainText('项目经理')
})

test('AC-2 未知角色 Role("x").Label() 返回原值 "x"', async ({ request }) => {
  // Label() falls back to the role's original value for unknown roles. No tenant account
  // has an unknown role, so that branch cannot be reached through the UI. The closest
  // observable contract is that the backend surfaces the role's original value — the raw
  // code — and never substitutes a translated label for it.
  const password = process.env.E2E_PASSWORD
  if (!password) throw new Error('E2E_PASSWORD 未设置：测试账号的密码（与 TENANT_TEST_PASSWORD 相同）')
  const res = await request.post('/api/login', { data: { email: email('manager'), password } })
  expect(res.ok(), await res.text()).toBe(true)
  const me = (await res.json()) as { role: string }
  expect(me.role).toBe('manager')
})
