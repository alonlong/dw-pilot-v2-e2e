import { screen } from '@testing-library/react'
import { describe, expect, test } from 'vitest'
import { apiError, mockApi, renderApp } from '@/test/utils'

describe('AppRoutes', () => {
  test('AC-3 login page does not show the build version', async () => {
    mockApi({
      'GET /api/me': apiError(401, 'unauthenticated'),
      'GET /api/version': { body: { sha: '6109dd8230807cf1' } },
    })
    renderApp('/login')
    await screen.findByRole('button', { name: '登录' })
    expect(document.body).not.toHaveTextContent('6109dd8')
    expect(screen.queryByRole('contentinfo')).toBeNull()
  })
})
