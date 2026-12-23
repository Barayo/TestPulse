import { describe, expect, it, vi, beforeEach } from 'vitest'
import { renderHook, waitFor } from '@testing-library/react'
import { useSampleProjectRunHistory } from './useSampleProjectRunHistory'
import { api } from '@/lib/api'

vi.mock('@/lib/api', () => ({ api: { GET: vi.fn() } }))
const mockGET = vi.mocked(api.GET)

beforeEach(() => {
  vi.resetAllMocks()
})

const tenRunsNewestFirst = Array.from({ length: 10 }, (_, i) => ({
  id: `r${10 - i}`,
  key: `SP-R${10 - i}`,
  passRate: (10 - i) * 5,
  createdAt: `2026-01-${String(10 - i).padStart(2, '0')}T00:00:00Z`,
}))

describe('useSampleProjectRunHistory', () => {
  it('discovers the public project flagged isSample, then fetches its last 10 runs', async () => {
    mockGET.mockImplementation((path: string) => {
      if (path === '/api/v1/public/projects')
        return Promise.resolve({
          data: [
            { id: 'p0', key: 'OTHER', name: 'Other Public Project', archived: false, isSample: false, createdAt: '' },
            { id: 'p1', key: 'SP', name: 'Sample Project', archived: false, isSample: true, createdAt: '' },
          ],
          response: { ok: true },
        })
      if (path === '/api/v1/public/projects/{projectKey}/runs')
        return Promise.resolve({ data: { items: tenRunsNewestFirst, nextCursor: null }, response: { ok: true } })
      return Promise.resolve({ data: undefined, response: { ok: false } })
    })

    const { result } = renderHook(() => useSampleProjectRunHistory())

    await waitFor(() => expect(result.current.loaded).toBe(true))
    expect(mockGET).toHaveBeenCalledWith('/api/v1/public/projects/{projectKey}/runs', {
      params: { path: { projectKey: 'SP' }, query: { limit: 10 } },
      signal: expect.any(AbortSignal),
    })
    expect(result.current.points).toHaveLength(10)
    expect(result.current.points[0].createdAt).toBe('2026-01-01T00:00:00Z')
  })

  it('never calls an authenticated endpoint — this mounts pre-login', async () => {
    mockGET.mockImplementation((path: string) => {
      if (path === '/api/v1/public/projects')
        return Promise.resolve({ data: [{ id: 'p1', key: 'SP', name: 'Sample Project', archived: false, isSample: true, createdAt: '' }], response: { ok: true } })
      if (path === '/api/v1/public/projects/{projectKey}/runs')
        return Promise.resolve({ data: { items: [], nextCursor: null }, response: { ok: true } })
      return Promise.resolve({ data: undefined, response: { ok: false } })
    })

    renderHook(() => useSampleProjectRunHistory())

    await waitFor(() => expect(mockGET).toHaveBeenCalled())
    for (const call of mockGET.mock.calls) {
      expect(String(call[0])).not.toMatch(/^\/api\/v1\/projects/)
    }
  })

  it('loads, with an empty, not-error result, when no public project is flagged isSample', async () => {
    mockGET.mockImplementation((path: string) => {
      if (path === '/api/v1/public/projects')
        return Promise.resolve({ data: [{ id: 'p0', key: 'OTHER', name: 'Other', archived: false, isSample: false, createdAt: '' }], response: { ok: true } })
      return Promise.resolve({ data: undefined, response: { ok: false } })
    })

    const { result } = renderHook(() => useSampleProjectRunHistory())

    await waitFor(() => expect(result.current.loaded).toBe(true))
    expect(result.current.points).toEqual([])
  })

  it('loads, with an empty, not-error result, when the publicProjectsEnabled kill switch is off (empty list)', async () => {
    mockGET.mockImplementation((path: string) => {
      if (path === '/api/v1/public/projects') return Promise.resolve({ data: [], response: { ok: true } })
      return Promise.resolve({ data: undefined, response: { ok: false } })
    })

    const { result } = renderHook(() => useSampleProjectRunHistory())

    await waitFor(() => expect(result.current.loaded).toBe(true))
    expect(result.current.points).toEqual([])
  })

  it('loads, with an empty, not-error result, on a network failure', async () => {
    mockGET.mockImplementation(() => Promise.reject(new Error('network error')))

    const { result } = renderHook(() => useSampleProjectRunHistory())

    await waitFor(() => expect(result.current.loaded).toBe(true))
    expect(result.current.points).toEqual([])
  })
})
