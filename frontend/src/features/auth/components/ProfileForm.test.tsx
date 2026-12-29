import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ProfileForm } from './ProfileForm'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const profile = {
  id: 'u1',
  nama: 'Ahmad',
  email: 'ahmad@contoh.com',
  no_hp: '0812',
  jenis_kelamin: 'L' as const,
  asal_daerah: 'Tanjungpinang',
  status_pelajar: 'mahasiswa' as const,
  is_active: true,
  is_super_admin: false,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
}

function renderForm() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={queryClient}>
      <ProfileForm user={profile} />
    </QueryClientProvider>,
  )
}

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('ProfileForm', () => {
  it('mengirim perubahan profil dan menampilkan sukses', async () => {
    const user = userEvent.setup()
    const fetchMock = vi
      .fn()
      .mockResolvedValue(jsonResponse({ data: { ...profile, nama: 'Ahmad Baru' } }))
    vi.stubGlobal('fetch', fetchMock)
    renderForm()

    const nameInput = screen.getByLabelText('Nama lengkap')
    await user.clear(nameInput)
    await user.type(nameInput, 'Ahmad Baru')
    await user.click(screen.getByRole('button', { name: 'Simpan perubahan' }))

    expect(await screen.findByText('Profil tersimpan')).toBeInTheDocument()
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('http://localhost:8080/api/v1/me')
    expect(init.method).toBe('PATCH')
    expect(JSON.parse(String(init.body))).toMatchObject({ nama: 'Ahmad Baru' })
  })

  it('memetakan error validasi 422 ke field', async () => {
    const user = userEvent.setup()
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(
          {
            error: {
              code: 'VALIDATION_ERROR',
              message: 'Data tidak valid',
              details: [{ field: 'nama', message: 'Nama wajib diisi.' }],
            },
          },
          422,
        ),
      ),
    )
    renderForm()

    const nameInput = screen.getByLabelText('Nama lengkap')
    await user.clear(nameInput)
    await user.click(screen.getByRole('button', { name: 'Simpan perubahan' }))

    await waitFor(() => expect(screen.getByText('Nama wajib diisi.')).toBeInTheDocument())
  })
})
