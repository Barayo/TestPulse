import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { RunHistorySparkline } from './RunHistorySparkline'

describe('RunHistorySparkline', () => {
  it('shows a muted pulsing skeleton while loading, never decorative/fake data', () => {
    render(<RunHistorySparkline points={[]} loaded={false} ariaLabel="Last 10 runs" />)
    expect(screen.queryByLabelText('Last 10 runs')).not.toBeInTheDocument()
    expect(screen.queryByTestId('run-history-bar')).not.toBeInTheDocument()
  })

  it('shows a dashed empty line, not an error, when there is no data once loaded', () => {
    render(<RunHistorySparkline points={[]} loaded={true} ariaLabel="Last 10 runs" />)
    expect(screen.queryByTestId('run-history-bar')).not.toBeInTheDocument()
    expect(screen.queryByLabelText('Last 10 runs')).not.toBeInTheDocument()
  })

  it('renders one bar per run once loaded, with an accessible name on the group', () => {
    render(
      <RunHistorySparkline
        points={[
          { passRate: 90, createdAt: '2026-01-01T00:00:00Z' },
          { passRate: 40, createdAt: '2026-01-02T00:00:00Z' },
        ]}
        loaded={true}
        ariaLabel="Last 10 runs"
      />,
    )
    const group = screen.getByLabelText('Last 10 runs')
    const bars = screen.getAllByTestId('run-history-bar')
    expect(bars).toHaveLength(2)
    bars.forEach((bar) => expect(group).toContainElement(bar))
  })

  it('colors each bar by the same health band as HealthBar/HealthRing', () => {
    render(
      <RunHistorySparkline
        points={[
          { passRate: 90, createdAt: '2026-01-01T00:00:00Z' },
          { passRate: 60, createdAt: '2026-01-02T00:00:00Z' },
          { passRate: 20, createdAt: '2026-01-03T00:00:00Z' },
        ]}
        loaded={true}
        ariaLabel="Last 10 runs"
      />,
    )
    const bars = screen.getAllByTestId('run-history-bar')
    expect(bars[0].className).toContain('bg-primary')
    expect(bars[1].className).toContain('bg-secondary')
    expect(bars[2].className).toContain('bg-destructive')
  })

  it('gives a true 0% run a visible minimum sliver, like HealthBar/HealthRing', () => {
    render(<RunHistorySparkline points={[{ passRate: 0, createdAt: '2026-01-01T00:00:00Z' }]} loaded={true} ariaLabel="Last 10 runs" />)
    const bar = screen.getByTestId('run-history-bar')
    expect(bar).toHaveStyle({ height: '8%' })
    expect(bar.className).toContain('bg-destructive')
  })

  it('renders a run with no computed pass rate as a neutral bar, not a false 0%', () => {
    render(<RunHistorySparkline points={[{ passRate: null, createdAt: '2026-01-01T00:00:00Z' }]} loaded={true} ariaLabel="Last 10 runs" />)
    const bar = screen.getByTestId('run-history-bar')
    expect(bar.className).toContain('bg-muted-foreground/40')
    expect(bar.className).not.toContain('bg-primary')
    expect(bar.className).not.toContain('bg-destructive')
  })
})
