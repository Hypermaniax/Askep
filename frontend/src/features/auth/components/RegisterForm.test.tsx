import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { RegisterForm } from './RegisterForm'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function LoginMarker() {
  const state = useLocation().state as { registeredEmail?: string } | null
  return <p>Login untuk {state?.registeredEmail}</p>
}

function renderRegister() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={['/register']}>
        <Routes>
          <Route path="/register" element={<RegisterForm />} />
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

describe('RegisterForm', () => {
  it('mengirim data pendaftaran dan mengarahkan ke login', async () => {
    const user = userEvent.setup()
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse(
        {
          data: {
            id: 'u1',
            nama: 'Siti',
            email: 'siti@contoh.com',
            no_hp: '',
            jenis_kelamin: '',
            asal_daerah: '',
            status_pelajar: 'pelajar',
            is_active: true,
            is_super_admin: false,
            created_at: '2026-01-01T00:00:00Z',
            updated_at: '2026-01-01T00:00:00Z',
          },
        },
        201,
      ),
    )
    vi.stubGlobal('fetch', fetchMock)
    renderRegister()

    await user.type(screen.getByLabelText('Nama lengkap'), 'Siti')
    await user.type(screen.getByLabelText('Email'), 'siti@contoh.com')
    await user.type(screen.getByLabelText('Password'), 'rahasia123')
    await user.click(screen.getByRole('button', { name: 'Buat akun' }))

    expect(await screen.findByText('Login untuk siti@contoh.com')).toBeInTheDocument()
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('http://localhost:8080/api/v1/auth/register')
    expect(init.method).toBe('POST')
    expect(JSON.parse(String(init.body))).toEqual({
      nama: 'Siti',
      email: 'siti@contoh.com',
      password: 'rahasia123',
    })
  })

  it('menampilkan pesan saat email sudah terdaftar', async () => {
    const user = userEvent.setup()
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValue(
          jsonResponse({ error: { code: 'CONFLICT', message: 'Email sudah terdaftar.' } }, 409),
        ),
    )
    renderRegister()

    await user.type(screen.getByLabelText('Nama lengkap'), 'Siti')
    await user.type(screen.getByLabelText('Email'), 'siti@contoh.com')
    await user.type(screen.getByLabelText('Password'), 'rahasia123')
    await user.click(screen.getByRole('button', { name: 'Buat akun' }))

    expect(
      await screen.findByText('Email sudah terdaftar. Gunakan email lain.'),
    ).toBeInTheDocument()
  })
})
