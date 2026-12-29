import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { LoginForm } from './LoginForm'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const userFixture = {
  id: 'u1',
  nama: 'Ahmad',
  email: 'ahmad@contoh.com',
  no_hp: '',
  jenis_kelamin: '',
  asal_daerah: '',
  status_pelajar: 'mahasiswa',
  is_active: true,
  is_super_admin: false,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
}

function renderLogin() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={['/login']}>
        <Routes>
          <Route path="/login" element={<LoginForm />} />
          <Route path="/register" element={<p>Halaman daftar</p>} />
          <Route path="/dashboard" element={<p>Dashboard tujuan</p>} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('LoginForm', () => {
  it('menampilkan validasi field sebelum mengirim', async () => {
    const user = userEvent.setup()
    const fetchMock = vi.fn()
    vi.stubGlobal('fetch', fetchMock)
    renderLogin()

    await user.click(screen.getByRole('button', { name: 'Masuk' }))

    expect(await screen.findByText('Email wajib diisi.')).toBeInTheDocument()
    expect(screen.getByText('Password wajib diisi.')).toBeInTheDocument()
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('mengirim login dengan kredensial cookie dan masuk ke dashboard', async () => {
    const user = userEvent.setup()
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: userFixture }))
    vi.stubGlobal('fetch', fetchMock)
    renderLogin()

    await user.type(screen.getByLabelText('Email'), 'ahmad@contoh.com')
    await user.type(screen.getByLabelText('Password'), 'rahasia123')
    await user.click(screen.getByRole('button', { name: 'Masuk' }))

    expect(await screen.findByText('Dashboard tujuan')).toBeInTheDocument()
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('http://localhost:8080/api/v1/auth/login')
    expect(init.method).toBe('POST')
    expect(init.credentials).toBe('include')
    expect(JSON.parse(String(init.body))).toEqual({
      email: 'ahmad@contoh.com',
      password: 'rahasia123',
    })
    expect(window.localStorage.length).toBe(0)
  })

  it('bisa menampilkan dan menyembunyikan password', async () => {
    const user = userEvent.setup()
    renderLogin()

    const password = screen.getByLabelText('Password')
    expect(password).toHaveAttribute('type', 'password')

    await user.click(screen.getByRole('button', { name: 'Tampilkan password' }))
    expect(password).toHaveAttribute('type', 'text')
    expect(screen.getByRole('button', { name: 'Sembunyikan password' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )

    await user.click(screen.getByRole('button', { name: 'Sembunyikan password' }))
    expect(password).toHaveAttribute('type', 'password')
  })

  it('menampilkan pesan generik saat email atau password salah', async () => {
    const user = userEvent.setup()
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValue(
          jsonResponse(
            { error: { code: 'UNAUTHORIZED', message: 'Email atau password salah.' } },
            401,
          ),
        ),
    )
    renderLogin()

    await user.type(screen.getByLabelText('Email'), 'salah@contoh.com')
    await user.type(screen.getByLabelText('Password'), 'salah123')
    await user.click(screen.getByRole('button', { name: 'Masuk' }))

    await waitFor(() => expect(screen.getByText('Email atau password salah.')).toBeInTheDocument())
  })
})
