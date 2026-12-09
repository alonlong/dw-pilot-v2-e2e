import { screen } from '@testing-library/react'
import { describe, expect, test } from 'vitest'
import { apiError, mockApi, renderApp } from '@/test/utils'

describe('AppRoutes', () => {
  test('AC-3 login page does not show the version', async () => {
    mockApi({
      'GET /api/me': apiError(401, 'unauthenticated'),
      'GET /api/version': { body: { sha: '6109dd8230807cf1' } },
    })
    renderApp('/login')
    await screen.findByRole('button', { name: '登录' })
    expect(screen.queryByText(/6109dd8/)).toBeNull()
    expect(screen.queryByRole('contentinfo')).toBeNull()
  })
})
