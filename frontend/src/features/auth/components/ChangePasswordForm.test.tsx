import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ChangePasswordForm } from './ChangePasswordForm'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function LoginMarker() {
  const state = useLocation().state as { passwordChanged?: boolean } | null
  return <p>{state?.passwordChanged ? 'Password berhasil diubah' : 'Login'}</p>
}

function renderForm() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={['/profile/password']}>
        <Routes>
          <Route path="/profile/password" element={<ChangePasswordForm />} />
          <Route path="/login" element={<LoginMarker />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('ChangePasswordForm', () => {
  it('memvalidasi konfirmasi password baru', async () => {
    const user = userEvent.setup()
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)
    renderForm()

    await user.type(screen.getByLabelText('Password saat ini'), 'lama12345')
    await user.type(screen.getByLabelText('Password baru'), 'baru12345')
    await user.type(screen.getByLabelText('Konfirmasi password baru'), 'berbeda123')
    await user.click(screen.getByRole('button', { name: 'Ubah password' }))

    expect(await screen.findByText('Konfirmasi password baru tidak sama.')).toBeInTheDocument()
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('mengirim ganti password lalu mengarahkan ke login', async () => {
    const user = userEvent.setup()
    const fetchMock = vi
      .fn()
      .mockResolvedValue(jsonResponse({ data: { status: 'password_changed' } }))
    vi.stubGlobal('fetch', fetchMock)
    renderForm()

    await user.type(screen.getByLabelText('Password saat ini'), 'lama12345')
    await user.type(screen.getByLabelText('Password baru'), 'baru12345')
    await user.type(screen.getByLabelText('Konfirmasi password baru'), 'baru12345')
    await user.click(screen.getByRole('button', { name: 'Ubah password' }))

    expect(await screen.findByText('Password berhasil diubah')).toBeInTheDocument()
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('http://localhost:8080/api/v1/me/password')
    expect(JSON.parse(String(init.body))).toEqual({
      current_password: 'lama12345',
      new_password: 'baru12345',
    })
  })
})
