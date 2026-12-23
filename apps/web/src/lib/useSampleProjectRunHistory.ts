import { useEffect, useState } from 'react'
import { api } from '@/lib/api'
import type { RunPassRateHistory } from '@/lib/useRunPassRateHistory'

const RUN_COUNT = 10

const empty: RunPassRateHistory = { points: [], loaded: false }

// AuthLayout's pre-login sparkline (#245): the Sample Project is the
// product's showroom (CLAUDE.md's standing rule) and the only project
// guaranteed public on a fresh install, but this mounts on the login
// screen itself — no projectKey route param to read its key from like
// useRunPassRateHistory's callers have. A real two-hop fetch: discover the
// one public project flagged isSample via the existing public-project-
// discovery endpoint, then its last 10 runs via the same endpoint
// useRunPassRateHistory already calls. Never falls back to decorative
// data — no sample project found, an empty public-projects list (the
// instance-wide publicProjectsEnabled kill switch), or a network failure
// all resolve to `loaded: true, points: []`, which RunHistorySparkline
// renders as its existing dashed "no data" state, not an error.
export function useSampleProjectRunHistory(): RunPassRateHistory {
  const [history, setHistory] = useState<RunPassRateHistory>(empty)

  useEffect(() => {
    let cancelled = false
    const controller = new AbortController()
    const signal = controller.signal

    void api
      .GET('/api/v1/public/projects', { signal })
      .then(({ data }) => {
        if (cancelled) return undefined
        const sample = (data ?? []).find((p) => p.isSample)
        if (!sample) {
          setHistory({ ...empty, loaded: true })
          return undefined
        }
        return api.GET('/api/v1/public/projects/{projectKey}/runs', {
          params: { path: { projectKey: sample.key }, query: { limit: RUN_COUNT } },
          signal,
        })
      })
      .then((result) => {
        if (cancelled || !result) return
        const points = (result.data?.items ?? [])
          .slice()
          .reverse()
          .map((r) => ({ passRate: r.passRate ?? null, createdAt: r.createdAt }))
        setHistory({ points, loaded: true })
      })
      .catch(() => {
        if (!cancelled) setHistory({ ...empty, loaded: true })
      })
    return () => {
      cancelled = true
      controller.abort()
    }
  }, [])

  return history
}
