import { describe, expect, it, beforeEach } from 'vitest'
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { TipsPopover } from './TipsPopover'

const STORAGE_KEY = 'testpulse.seenTipIds'

beforeEach(() => {
  window.localStorage.clear()
})

describe('TipsPopover', () => {
  it('shows an unseen-tip indicator when the popover has never been opened on this browser', () => {
    render(<TipsPopover />)
    const trigger = screen.getByRole('button', { name: /tips/i })
    expect(trigger.querySelector('[data-unseen-indicator]')).toBeInTheDocument()
  })

  it('does not show the indicator once every tip has already been marked seen', () => {
    window.localStorage.setItem(
      STORAGE_KEY,
      JSON.stringify(['projectSwitcher', 'runShortcuts', 'coverageMatrix', 'runCompare', 'webhooks']),
    )
    render(<TipsPopover />)
    const trigger = screen.getByRole('button', { name: /tips/i })
    expect(trigger.querySelector('[data-unseen-indicator]')).not.toBeInTheDocument()
  })

  it('opens a dialog listing every tip, each with an icon and short text, when the trigger is clicked', async () => {
    const user = userEvent.setup()
    render(<TipsPopover />)
    await user.click(screen.getByRole('button', { name: /tips/i }))

    const dialog = await screen.findByRole('dialog')
    expect(within(dialog).getByText(/⌘K/i)).toBeInTheDocument()
    expect(within(dialog).getAllByRole('listitem').length).toBeGreaterThanOrEqual(5)
  })

  it('clears the unseen indicator for this browser once the popover has been opened', async () => {
    const user = userEvent.setup()
    render(<TipsPopover />)
    await user.click(screen.getByRole('button', { name: /tips/i }))
    await screen.findByRole('dialog')

    const trigger = screen.getByRole('button', { name: /tips/i })
    expect(trigger.querySelector('[data-unseen-indicator]')).not.toBeInTheDocument()
  })

  it('persists the seen-state across a reload (remount) once opened at least once', async () => {
    const user = userEvent.setup()
    const { unmount } = render(<TipsPopover />)
    await user.click(screen.getByRole('button', { name: /tips/i }))
    await screen.findByRole('dialog')
    unmount()

    render(<TipsPopover />)
    const trigger = screen.getByRole('button', { name: /tips/i })
    expect(trigger.querySelector('[data-unseen-indicator]')).not.toBeInTheDocument()
  })

  it('closes when Escape is pressed', async () => {
    const user = userEvent.setup()
    render(<TipsPopover />)
    await user.click(screen.getByRole('button', { name: /tips/i }))
    await screen.findByRole('dialog')

    await user.keyboard('{Escape}')
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })
})
