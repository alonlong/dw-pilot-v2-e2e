import { screen } from '@testing-library/react'
import { describe, expect, test } from 'vitest'
import { jobs, meAs, mockApi, renderApp } from '@/test/utils'

describe('NotFoundPage', () => {
  test('AC-1 404 页面标题为「页面不存在或已移动」', async () => {
    mockApi({
      'GET /api/me': { body: meAs('field') },
      'GET /api/jobs': { body: { jobs } },
    })
    renderApp('/no-such-path')
    expect(await screen.findByText('页面不存在或已移动')).toBeInTheDocument()
    expect(screen.queryByText(/Not Found/i)).toBeNull()
  })
})
