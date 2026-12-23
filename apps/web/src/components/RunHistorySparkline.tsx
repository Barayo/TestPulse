import { healthColor } from '@/components/HealthBar'

// Same health bands as healthColor's background classes, matched to a text
// color too — the glow beneath each bar (.run-history-bar::after, index.css)
// reads currentColor, which only resolves from a text-* class, not bg-*.
function healthTextColor(rate: number): string {
  if (rate >= 80) return 'text-primary'
  if (rate >= 50) return 'text-secondary'
  return 'text-destructive'
}

// Skeleton heights are illustrative only (aria-hidden, no real data yet) —
// picked to read as a plausible, varied run history rather than a flat bar.
const SKELETON_HEIGHTS = [40, 70, 55, 85, 60, 75, 45]

// The product's real "pulse": actual pass rates across a project's recent
// runs, replacing AuthLayout's old decorative RUN_STRIP_BARS array (#245).
// One component, mounted on both the pre-login screen (the public Sample
// Project) and the authenticated project landing page's summary strip —
// same data shape (RunPassRateHistory), same visual, two real data sources.
// Never falls back to decorative/fake bars: `loaded === false` shows a
// muted pulsing skeleton, and `loaded === true` with zero points shows the
// same dashed "no data" line this app already uses elsewhere (HealthBar.tsx's
// ProgressBar, RunStatusBreakdown's empty state) — not an error banner,
// since a pre-login screen has no business surfacing a backend failure.
export function RunHistorySparkline({
  points,
  loaded,
  ariaLabel,
}: {
  points: { passRate: number | null; createdAt: string }[]
  loaded: boolean
  ariaLabel: string
}) {
  if (!loaded) {
    return (
      <div aria-hidden="true" className="flex h-[34px] items-end gap-1">
        {SKELETON_HEIGHTS.map((h, i) => (
          <span
            key={i}
            className="min-w-[5px] max-w-2.5 flex-1 animate-pulse rounded-t-[3px] rounded-b-[1px] bg-muted motion-reduce:animate-none motion-reduce:opacity-60"
            style={{ height: `${h}%` }}
          />
        ))}
      </div>
    )
  }

  if (points.length === 0) {
    return (
      <div className="flex h-[34px] items-center">
        <span
          aria-hidden="true"
          className="block h-0.5 w-full rounded-full border-[1.5px] border-dashed border-muted-foreground/30"
        />
      </div>
    )
  }

  return (
    <div aria-label={ariaLabel} className="flex h-[34px] items-end gap-1">
      {points.map((p, i) => {
        const pct = p.passRate ?? 0
        // Same visible-minimum-sliver floor as HealthBar/ProgressBar/HealthRing
        // — a true 0% run must still read as a bar, not disappear into the row.
        const height = Math.max(pct, 8)
        const colorClass = p.passRate === null ? 'bg-muted-foreground/40 text-muted-foreground' : `${healthColor(p.passRate)} ${healthTextColor(p.passRate)}`
        return (
          <span
            key={i}
            data-testid="run-history-bar"
            className={`run-history-bar relative min-w-[5px] max-w-2.5 flex-1 rounded-t-[3px] rounded-b-[1px] ${colorClass}`}
            style={{ height: `${height}%` }}
          />
        )
      })}
    </div>
  )
}
