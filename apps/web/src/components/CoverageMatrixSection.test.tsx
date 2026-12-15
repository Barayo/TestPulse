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
})
