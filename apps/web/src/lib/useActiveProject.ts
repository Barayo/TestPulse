import { useEffect, useState } from 'react'
import { useMatch } from 'react-router'
import { api } from '@/lib/api'

// A project is "active" on /projects/:projectKey directly, or indirectly on
// /runs/:runKey and its sub-routes like /runs/:runKey/items/:caseKey
// (resolved by fetching the run to find its project's key — Run carries
// projectKey alongside its internal projectId specifically for this, since
// a run's own route isn't nested under its project's). The comparison route
// (/runs/compare/:runKeyA/:runKeyB) needs its own match checked first (#235)
// — otherwise /runs/:runKey/* greedily matches "compare" itself as runKey,
// fetching a nonexistent run and leaving no project resolved.
export function useActiveProjectId(): string | undefined {
  const projectMatch = useMatch('/projects/:projectKey/*')
  const compareMatch = useMatch('/runs/compare/:runKeyA/:runKeyB')
  const runMatch = useMatch('/runs/:runKey/*')
  const [runProjectKey, setRunProjectKey] = useState<string>()

  const effectiveRunKey = compareMatch?.params.runKeyA ?? runMatch?.params.runKey

  useEffect(() => {
    const runKey = effectiveRunKey
    if (!runKey) {
      setRunProjectKey(undefined)
      return
    }
    let cancelled = false
    void api
      .GET('/api/v1/runs/{runKey}', { params: { path: { runKey } } })
      .then(({ data }) => {
        if (!cancelled) setRunProjectKey(data?.projectKey)
      })
      .catch(() => {
        if (!cancelled) setRunProjectKey(undefined)
      })
    return () => {
      cancelled = true
    }
  }, [effectiveRunKey])

  return projectMatch?.params.projectKey ?? runProjectKey
}
