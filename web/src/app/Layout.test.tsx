import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'
import type { Role } from '@/api'
import { apiError, jobs, meAs, mockApi, renderApp } from '@/test/utils'
import { AppRoutes } from './AppRoutes'
import { createQueryClient } from './queryClient'

const base = {
  'GET /api/jobs': { body: { jobs } },
  'GET /api/reports': { body: { rows: [] } },
}

describe('Layout', () => {
  it('shows user name, role, tenant and a logout button', async () => {
    mockApi({ ...base, 'GET /api/me': { body: meAs('manager') } })
    renderApp('/reports')
    const banner = await screen.findByRole('banner')
    expect(within(banner).getByText('测试manager')).toBeInTheDocument()
    expect(within(banner).getByText('项目经理')).toBeInTheDocument()
    expect(within(banner).getByText('试点租户一')).toBeInTheDocument()
    expect(within(banner).getByRole('button', { name: '登出' })).toBeInTheDocument()
  })

  it.each<[Role, boolean]>([
    ['admin', true],
    ['manager', true],
    ['finance', true],
    ['field', false],
  ])('summary nav for %s: %s', async (role, visible) => {
    mockApi({ ...base, 'GET /api/me': { body: meAs(role) } })
    renderApp('/reports')
    const nav = await screen.findByRole('navigation', { name: '主导航' })
    expect(within(nav).getByRole('link', { name: '日报台账' })).toBeInTheDocument()
    expect(within(nav).queryByRole('link', { name: '工时汇总' }) !== null).toBe(visible)
  })

  it('logs out and returns to /login', async () => {
    let signedIn = true
    const { calls } = mockApi({
      ...base,
      'GET /api/me': () => (signedIn ? { body: meAs('field') } : apiError(401, 'unauthenticated')),
      'POST /api/logout': () => {
        signedIn = false
        return { status: 204 }
      },
    })
    renderApp('/reports')
    await userEvent.click(await screen.findByRole('button', { name: '登出' }))
    await waitFor(() => expect(screen.getByTestId('location')).toHaveTextContent('/login'))
    expect(calls.some((c) => c.method === 'POST' && c.path === '/api/logout')).toBe(true)
  })

  it('sends the user to /login when a call reports the session expired', async () => {
    let expired = false
    mockApi({
      'GET /api/me': () => (expired ? apiError(401, 'unauthenticated') : { body: meAs('field') }),
      'GET /api/jobs': { body: { jobs } },
      'GET /api/reports': () => {
        expired = true
        return apiError(401, 'unauthenticated')
      },
    })
    renderApp('/reports')
    await waitFor(() => expect(screen.getByTestId('location')).toHaveTextContent('/login'))
  })

  it('shows an error with retry when the session check fails', async () => {
    mockApi({ 'GET /api/me': apiError(503, 'tenant_outdated') })
    renderApp('/reports')
    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('系统正在升级数据')
    expect(within(alert).getByRole('button', { name: '重试' })).toBeInTheDocument()
  })

  it('AC-1 footer shows the first 7 chars of the build sha', async () => {
    mockApi({
      ...base,
      'GET /api/me': { body: meAs('field') },
      'GET /api/version': { body: { sha: '6109dd8230807cf1' } },
    })
    renderApp('/')
    const footer = await screen.findByRole('contentinfo')
    expect(await within(footer).findByText('版本 6109dd8')).toBeInTheDocument()
    expect(footer.textContent).not.toContain('6109dd82')
  })

  it('AC-2 footer hides the version and shows no error when the request fails', async () => {
    const { calls } = mockApi({
      ...base,
      'GET /api/me': { body: meAs('field') },
      'GET /api/version': apiError(500, 'internal'),
    })
    // Default client (retries enabled) to prove the version query itself does not retry.
    const queryClient = createQueryClient()
    render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter initialEntries={['/']}>
          <AppRoutes />
        </MemoryRouter>
      </QueryClientProvider>,
    )
    await screen.findByRole('banner')
    await waitFor(() => expect(queryClient.getQueryState(['version'])?.status).toBe('error'))
    expect(screen.getByRole('contentinfo').textContent).not.toContain('版本')
    expect(screen.queryByRole('alert')).toBeNull()
    expect(calls.filter((c) => c.path === '/api/version')).toHaveLength(1)
  })
})
