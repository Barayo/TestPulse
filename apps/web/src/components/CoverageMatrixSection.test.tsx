import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { CoverageMatrixSection } from './CoverageMatrixSection'
import type { components } from '@testpulse/shared/api'

type CoverageMatrix = components['schemas']['CoverageMatrix']

const matrix: CoverageMatrix = {
  configurations: [{ runKey: 'p1-R1', label: 'Chrome' }],
  cases: [
    {
      caseKey: 'p1-1',
      title: 'Login works',
      cells: { 'p1-R1': { runItemKey: 'i1', status: 'failed' } },
    },
  ],
}

function renderMatrix(m: CoverageMatrix) {
  return render(
    <MemoryRouter>
      <CoverageMatrixSection matrix={m} />
    </MemoryRouter>,
  )
}

describe('CoverageMatrixSection', () => {
  it('renders a filled cell using the shared StatusBadge, not hand-rolled dot+label markup (#231)', () => {
    const { container } = renderMatrix(matrix)
    const cellLink = screen.getByRole('link', { name: /failed/i })
    // StatusBadge's own markup signature (StatusBadge.tsx) — a `data-dot`
    // span, not the old inline `<span className={dotClass[...]}/>` with no
    // such attribute.
    expect(cellLink.querySelector('[data-dot]')).toBeInTheDocument()
    expect(container.querySelectorAll('[data-dot]')).toHaveLength(1)
  })

  it('fills the sticky case column with the same opaque color as the rest of the row, not a visibly different one (regression: #234, read as two panels)', () => {
    renderMatrix(matrix)
    const stickyCell = screen.getByText('Login works')
    expect(stickyCell).toHaveClass('bg-card')
    expect(stickyCell).not.toHaveClass('bg-muted')
    // Participates in the row's hover tint itself (Pepe's mock) — a flat
    // bg-card on the sticky cell alone would otherwise block the row's own
    // hover:bg-muted/50 from ever showing through it.
    expect(stickyCell).toHaveClass('group-hover:bg-muted/50')
    expect(stickyCell.closest('tr')).toHaveClass('group')
  })

  it('gives the header row one flat opaque tone, not a partially-transparent one that could read as a different gray than the sticky header cell', () => {
    const { container } = renderMatrix(matrix)
    const headerRow = container.querySelector('thead tr')
    expect(headerRow).toHaveClass('bg-muted')
    expect(headerRow).not.toHaveClass('bg-muted/70')
  })
})
