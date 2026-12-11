import { describe, expect, it } from 'vitest'

import router from './index'

describe('router', () => {
  it('does not register the retired face quality page', () => {
    const routes = router.getRoutes()

    expect(routes.some(route => route.name === 'FaceQualityReview')).toBe(false)
    expect(routes.some(route => route.path === '/face-quality-review')).toBe(false)
    expect(routes.some(route => String(route.meta.title ?? '').includes('人脸质检'))).toBe(false)
  })

  it('organizes visible menu routes into 3 groups (8 entries) with legacy redirects', () => {
    const mainRoute = router.getRoutes().find(r => r.path === '/')
    const visible = (mainRoute?.children || []).filter(r => !r.meta?.hidden)

    expect(visible.map(r => r.path)).toEqual([
      'dashboard',
      'photos',
      'people',
      'events',
      'display',
      'devices',
      'tasks',
      'config',
    ])
    expect(visible.map(r => r.meta?.group)).toEqual([
      'content',
      'content',
      'content',
      'content',
      'display',
      'display',
      'system',
      'system',
    ])

    const allRoutes = router.getRoutes()
    expect(allRoutes.some(r => r.path === '/analysis' && typeof r.redirect === 'function')).toBe(true)
    expect(allRoutes.some(r => r.path === '/thumbnails' && typeof r.redirect === 'function')).toBe(true)
    expect(allRoutes.some(r => r.path === '/geocode' && typeof r.redirect === 'function')).toBe(true)
    expect(allRoutes.some(r => r.path === '/system' && typeof r.redirect === 'function')).toBe(true)
  })
})
