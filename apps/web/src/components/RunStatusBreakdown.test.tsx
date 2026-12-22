import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { RunStatusBreakdown } from './RunStatusBreakdown'

describe('RunStatusBreakdown', () => {
  it('shows the overall pass rate', () => {
    render(<RunStatusBreakdown total={4} counts={{ pass: 3, failed: 1 }} />)
    expect(screen.getByText('75%')).toBeInTheDocument()
  })

  it('colors the pass-rate headline by status band, not flat foreground (visual-elevation-redesign)', () => {
    render(<RunStatusBreakdown total={4} counts={{ pass: 3, failed: 1 }} />)
    expect(screen.getByText('75%')).toHaveClass('text-status-progress-fg')
  })

  it('colors a healthy pass-rate headline with the healthy token', () => {
    render(<RunStatusBreakdown total={10} counts={{ pass: 9, failed: 1 }} />)
    expect(screen.getByText('90%')).toHaveClass('text-status-healthy-fg')
  })

  it('renders one bar segment per present status, proportionally sized', () => {
    render(<RunStatusBreakdown total={4} counts={{ pass: 3, failed: 1 }} />)
    const pass = screen.getByTestId('run-status-segment-pass')
    const failed = screen.getByTestId('run-status-segment-failed')
    expect(pass).toHaveStyle({ width: '75%' })
    expect(failed).toHaveStyle({ width: '25%' })
  })

  it('does not render a segment for a status with zero items', () => {
    render(<RunStatusBreakdown total={4} counts={{ pass: 3, failed: 1 }} />)
    expect(screen.queryByTestId('run-status-segment-blocked')).not.toBeInTheDocument()
  })

  it('gives every status its own resolved chart color', () => {
    render(
      <RunStatusBreakdown
        total={6}
        counts={{ pass: 1, failed: 1, skipped: 1, blocked: 1, pending: 1, retest: 1 }}
      />,
    )
    expect(screen.getByTestId('run-status-segment-pass')).toHaveStyle({ background: 'var(--chart-1)' })
    expect(screen.getByTestId('run-status-segment-skipped')).toHaveStyle({ background: 'var(--chart-2)' })
    expect(screen.getByTestId('run-status-segment-failed')).toHaveStyle({ background: 'var(--chart-3)' })
    expect(screen.getByTestId('run-status-segment-blocked')).toHaveStyle({ background: 'var(--chart-4)' })
    expect(screen.getByTestId('run-status-segment-pending')).toHaveStyle({ background: 'var(--chart-5)' })
  })

  it('gives retest a texture, not a plain flat color, so it never needs a 6th hue', () => {
    render(<RunStatusBreakdown total={1} counts={{ retest: 1 }} />)
    const retest = screen.getByTestId('run-status-segment-retest')
    expect(retest.style.backgroundImage).toContain('repeating-linear-gradient')
  })

  it('shows a legend covering all six statuses, including those at zero', () => {
    render(<RunStatusBreakdown total={2} counts={{ pass: 2 }} />)
    const legend = screen.getByRole('list', { name: /status breakdown/i })
    for (const status of ['pending', 'pass', 'failed', 'skipped', 'blocked', 'retest']) {
      expect(screen.getByText(new RegExp(`^${status}$`, 'i'))).toBeInTheDocument()
    }
    expect(legend).toHaveTextContent('2')
  })

  it('shows full chrome instead of a blank strip when the run has no items yet', () => {
    render(<RunStatusBreakdown total={0} counts={{}} />)
    expect(screen.getByText(/no items yet/i)).toBeInTheDocument()
  })

  it('shows a caller-supplied emptyMessage instead of the default run-scoped copy', () => {
    render(<RunStatusBreakdown total={0} counts={{}} emptyMessage="No runs yet in this project." />)
    expect(screen.getByText('No runs yet in this project.')).toBeInTheDocument()
    expect(screen.queryByText(/add cases to this run/i)).not.toBeInTheDocument()
  })

  describe('interactive segments', () => {
    it('each segment is a focusable button exposing status, count, and percentage as its accessible name', () => {
      render(<RunStatusBreakdown total={4} counts={{ pass: 3, failed: 1 }} />)
      const pass = screen.getByTestId('run-status-segment-pass')
      expect(pass.tagName).toBe('BUTTON')
      expect(pass).toHaveAccessibleName('Pass · 3 of 4 · 75%')
    })

    it('shows a tooltip with the exact status, count, and percentage on hover, and hides it again on unhover', async () => {
      const user = userEvent.setup()
      render(<RunStatusBreakdown total={4} counts={{ pass: 3, failed: 1 }} />)
      const failed = screen.getByTestId('run-status-segment-failed')
      expect(screen.queryByRole('tooltip')).not.toBeInTheDocument()
      await user.hover(failed)
      const tooltip = screen.getByRole('tooltip')
      expect(tooltip).toHaveTextContent('Failed')
      expect(tooltip).toHaveTextContent('1 of 4')
      expect(tooltip).toHaveTextContent('25%')
      await user.unhover(failed)
      expect(screen.queryByRole('tooltip')).not.toBeInTheDocument()
    })

    it('shows the tooltip on keyboard focus too', async () => {
      const user = userEvent.setup()
      render(<RunStatusBreakdown total={4} counts={{ pass: 3, failed: 1 }} />)
      await user.tab()
      expect(screen.getByTestId('run-status-segment-pass')).toHaveFocus()
      expect(screen.getByRole('tooltip')).toBeInTheDocument()
    })

    it('hovering a segment dims the other segments but not itself', async () => {
      const user = userEvent.setup()
      render(<RunStatusBreakdown total={4} counts={{ pass: 3, failed: 1 }} />)
      const pass = screen.getByTestId('run-status-segment-pass')
      const failed = screen.getByTestId('run-status-segment-failed')
      await user.hover(failed)
      expect(failed.className).not.toContain('opacity-40')
      expect(pass.className).toContain('opacity-40')
    })

    it('hovering a legend row dims the other bar segments, syncing the legend with the bar', async () => {
      const user = userEvent.setup()
      render(<RunStatusBreakdown total={4} counts={{ pass: 3, failed: 1 }} />)
      const pass = screen.getByTestId('run-status-segment-pass')
      const failedLegendRow = screen.getByText(/^failed$/i).closest('li')
      expect(failedLegendRow).not.toBeNull()
      await user.hover(failedLegendRow as HTMLElement)
      expect(pass.className).toContain('opacity-40')
    })
  })
})
