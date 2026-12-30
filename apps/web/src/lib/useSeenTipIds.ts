import { useCallback, useState } from 'react'

// localStorage, not a server round-trip (design.md D3, add-onboarding-guide):
// a tip resurfacing once on a new device/browser is low-stakes, unlike the
// first-run modal's exactly-once-per-account guarantee.
const STORAGE_KEY = 'testpulse.seenTipIds'

function readStored(): string[] {
  try {
    const parsed: unknown = JSON.parse(window.localStorage.getItem(STORAGE_KEY) ?? '[]')
    return Array.isArray(parsed) ? parsed.filter((id): id is string => typeof id === 'string') : []
  } catch {
    return []
  }
}

export function useSeenTipIds(): [string[], (ids: string[]) => void] {
  const [seenIds, setSeenIds] = useState<string[]>(readStored)

  const markSeen = useCallback((ids: string[]) => {
    const merged = Array.from(new Set([...readStored(), ...ids]))
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(merged))
    setSeenIds(merged)
  }, [])

  return [seenIds, markSeen]
}
