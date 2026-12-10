import { screen } from '@testing-library/react'
import { describe, expect, test } from 'vitest'
import { meAs, mockApi, renderApp } from '@/test/utils'

describe('NotFoundPage', () => {
  test('AC-1 未知路径显示「页面不存在」标题', async () => {
    mockApi({ 'GET /api/me': { body: meAs('field') } })
    renderApp('/no-such-page')
    expect(await screen.findByText('页面不存在')).toBeInTheDocument()
    expect(screen.queryByText(/Not Found/i)).toBeNull()
    // Make sure it is the 404 page that rendered
    expect(screen.getByRole('link', { name: '返回日报台账' })).toBeInTheDocument()
  })
})
