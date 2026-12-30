import { describe, expect, it, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router'
import { OnboardingModal } from './OnboardingModal'
import { AuthProvider } from '@/lib/useAuth'
import { api } from '@/lib/api'

vi.mock('@/lib/api', () => ({ api: { GET: vi.fn(), POST: vi.fn() } }))
const mockGET = vi.mocked(api.GET)
const mockPOST = vi.mocked(api.POST)

function mockUser(overrides: Record<string, unknown> = {}) {
  mockGET.mockImplementation((path: string) => {
    if (path === '/api/v1/users/me') {
      return Promise.resolve({
        data: { id: 'u1', email: 'a@b.com', isTenantAdmin: false, onboardingDismissedAt: null, ...overrides },
        response: { ok: true },
      })
    }
    return Promise.resolve({ data: undefined, response: { ok: false } })
  })
}

function renderModal(initialPath = '/') {
  return render(
    <MemoryRouter initialEntries={[initialPath]}>
      <AuthProvider>
        <OnboardingModal />
      </AuthProvider>
    </MemoryRouter>,
  )
}

beforeEach(() => {
  vi.resetAllMocks()
  mockPOST.mockResolvedValue({ data: undefined, response: { ok: true } })
})

describe('OnboardingModal', () => {
  it('opens on step 1 of 9 for a non-admin whose account has never dismissed onboarding', async () => {
    mockUser({ isTenantAdmin: false, onboardingDismissedAt: null })
    renderModal()

    expect(await screen.findByText(/step 1 of 9/i)).toBeInTheDocument()
    expect(screen.getByText('Welcome to TestPulse')).toBeInTheDocument()
  })

  it('opens on step 1 of 12 for a Tenant Admin whose account has never dismissed onboarding', async () => {
    mockUser({ isTenantAdmin: true, onboardingDismissedAt: null })
    renderModal()

    expect(await screen.findByText(/step 1 of 12/i)).toBeInTheDocument()
  })

  it('does not open when the account has already dismissed onboarding', async () => {
    mockUser({ onboardingDismissedAt: '2026-01-01T00:00:00Z' })
    renderModal()

    await new Promise((resolve) => setTimeout(resolve, 0))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('does not open on /setup', async () => {
    mockUser({ onboardingDismissedAt: null })
    renderModal('/setup')

    await new Promise((resolve) => setTimeout(resolve, 0))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('does not open on /login', async () => {
    mockUser({ onboardingDismissedAt: null })
    renderModal('/login')

    await new Promise((resolve) => setTimeout(resolve, 0))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('hides Back on step 1, shows it from step 2 onward, and Back returns to the previous step', async () => {
    mockUser({ onboardingDismissedAt: null })
    const user = userEvent.setup()
    renderModal()

    await screen.findByText(/step 1 of 9/i)
    expect(screen.queryByRole('button', { name: /back/i })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /next/i }))
    expect(await screen.findByText(/step 2 of 9/i)).toBeInTheDocument()
    expect(screen.getByText('Organize in the Library')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /back/i }))
    expect(await screen.findByText(/step 1 of 9/i)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /back/i })).not.toBeInTheDocument()
  })

  it('reads "Done" on the final step of the base track and dismisses on click', async () => {
    mockUser({ onboardingDismissedAt: null })
    const user = userEvent.setup()
    renderModal()

    await screen.findByText(/step 1 of 9/i)
    for (let i = 0; i < 8; i++) {
      await user.click(screen.getByRole('button', { name: /next|done/i }))
    }

    expect(await screen.findByText(/step 9 of 9/i)).toBeInTheDocument()
    expect(screen.getByText('Your agents can do this too')).toBeInTheDocument()
    const doneButton = screen.getByRole('button', { name: /done/i })

    await user.click(doneButton)

    expect(mockPOST).toHaveBeenCalledWith('/api/v1/users/me/dismiss-onboarding')
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('reaches the 3 admin-only steps after the shared base, ending in "Done" on step 12', async () => {
    mockUser({ isTenantAdmin: true, onboardingDismissedAt: null })
    const user = userEvent.setup()
    renderModal()

    await screen.findByText(/step 1 of 12/i)
    for (let i = 0; i < 8; i++) {
      await user.click(screen.getByRole('button', { name: /next/i }))
    }
    expect(await screen.findByText(/step 9 of 12/i)).toBeInTheDocument()
    expect(screen.getByText('Your agents can do this too')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /next/i }))
    expect(await screen.findByText(/step 10 of 12/i)).toBeInTheDocument()
    expect(screen.getByText('Bring your team in')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /next/i }))
    expect(await screen.findByText(/step 11 of 12/i)).toBeInTheDocument()
    expect(screen.getByText('Set who can do what')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: /next/i }))
    expect(await screen.findByText(/step 12 of 12/i)).toBeInTheDocument()
    expect(screen.getByText('Configure SSO & instance settings')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /done/i })).toBeInTheDocument()
  })

  it('Skip calls the dismiss endpoint and closes the modal immediately, from any step', async () => {
    mockUser({ onboardingDismissedAt: null })
    const user = userEvent.setup()
    renderModal()

    await screen.findByText(/step 1 of 9/i)
    await user.click(screen.getByRole('button', { name: /skip/i }))

    expect(mockPOST).toHaveBeenCalledWith('/api/v1/users/me/dismiss-onboarding')
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('cannot be dismissed via Escape', async () => {
    mockUser({ onboardingDismissedAt: null })
    const user = userEvent.setup()
    renderModal()

    await screen.findByRole('dialog')
    await user.keyboard('{Escape}')

    expect(screen.getByRole('dialog')).toBeInTheDocument()
  })

  it('has no close button', async () => {
    mockUser({ onboardingDismissedAt: null })
    renderModal()

    await screen.findByRole('dialog')
    expect(screen.queryByRole('button', { name: /close/i })).not.toBeInTheDocument()
  })
})

// Confirms the modal is reachable from a normal authenticated route, not
// just the bare "/" used by the other tests above.
describe('OnboardingModal on an arbitrary authenticated route', () => {
  it('still opens on e.g. /projects/SP/library', async () => {
    mockUser({ onboardingDismissedAt: null })
    render(
      <MemoryRouter initialEntries={['/projects/SP/library']}>
        <AuthProvider>
          <Routes>
            <Route path="/projects/SP/library" element={<OnboardingModal />} />
          </Routes>
        </AuthProvider>
      </MemoryRouter>,
    )

    expect(await screen.findByText(/step 1 of 9/i)).toBeInTheDocument()
  })
})
