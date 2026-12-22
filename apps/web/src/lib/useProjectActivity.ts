import { useEffect, useState } from 'react'
import { api } from '@/lib/api'
import { useDataRevision } from '@/lib/DataRevision'
import type { components } from '@testpulse/shared/api'

type AuditEntry = components['schemas']['AuditEntry']

const ENTRY_COUNT = 5
// When filtering to specific entity types (#247's per-page activity teasers
// on Suites/Library), the last ENTRY_COUNT entries project-wide would often
// filter down to near-nothing — fetch a wider window first, then cap the
// filtered result to ENTRY_COUNT. Still the one existing bounded,
// limit-capped feed (project-activity-feed) with no new backend param.
const FILTERED_FETCH_LIMIT = 50

export type ProjectActivity = {
  entries: AuditEntry[]
  loaded: boolean
}

const empty: ProjectActivity = { entries: [], loaded: false }

// The project landing page's Activity panel teaser: the last 5 audited
// writes, newest first, already ordered by the API
// (project-activity-feed) — no client-side sort needed. Mirrors
// useProjectReportsTeaser's dual-mode signature exactly.
export function useProjectActivity(
  projectKey: string | undefined,
  isMember: boolean,
  accessLoading: boolean,
  options?: { entityTypes?: string[] },
): ProjectActivity {
  const dataRevision = useDataRevision()
  const [activity, setActivity] = useState<ProjectActivity>(empty)
  const entityTypes = options?.entityTypes
  const entityTypesKey = entityTypes?.join(',')
  const limit = entityTypes ? FILTERED_FETCH_LIMIT : ENTRY_COUNT

  useEffect(() => {
    if (!projectKey || accessLoading) {
      setActivity(empty)
      return
    }
    let cancelled = false
    const controller = new AbortController()
    const signal = controller.signal

    const request = isMember
      ? api.GET('/api/v1/projects/{projectKey}/audit', {
          params: { path: { projectKey }, query: { limit } },
          signal,
        })
      : api.GET('/api/v1/public/projects/{projectKey}/audit', {
          params: { path: { projectKey }, query: { limit } },
          signal,
        })

    void request
      .then(({ data }) => {
        if (cancelled) return
        const all = data ?? []
        const entries = entityTypes ? all.filter((e) => entityTypes.includes(e.entityType)).slice(0, ENTRY_COUNT) : all
        setActivity({ entries, loaded: true })
      })
      .catch(() => {
        if (!cancelled) setActivity({ ...empty, loaded: true })
      })
    return () => {
      cancelled = true
      controller.abort()
    }
    // entityTypes itself isn't a dep (a fresh array literal every render would
    // refetch every render) — entityTypesKey is its stable, value-equal proxy.
  }, [projectKey, isMember, accessLoading, dataRevision, limit, entityTypesKey])

  return activity
}
