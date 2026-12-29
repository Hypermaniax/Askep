import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ActiveAsramaPicker } from '@/features/auth/components/ActiveAsramaPicker'
import { RequireAuth } from '@/routes/guards'
import { AuthProvider } from './AuthProvider'
import { useAuth } from './auth-context'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const regularUser = {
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

const asramas = [
  {
    id: 'a1',
    nama: 'Asrama Putra',
    jenis: 'putra',
    role_id: 'r1',
    role_nama: 'Pengelola',
    role_slug: 'pengelola',
  },
  {
    id: 'a2',
    nama: 'Asrama Putri',
    jenis: 'putri',
    role_id: 'r2',
    role_nama: 'Warga',
    role_slug: 'warga',
  },
]

function menuData(canManage: boolean) {
  return {
    asrama_id: null,
    all_asrama: false,
    menus: [
      {
        id: 'm1',
        kode: 'dashboard',
        label: 'Dashboard',
        path: '/dashboard',
        ikon: null,
        urutan: 1,
        aksi: { can_view: true, can_manage: false, can_import: false, can_export: false },
      },
      {
        id: 'm2',
        kode: 'berita',
        label: 'Berita',
        path: '/manage/news',
        ikon: null,
        urutan: 2,
        aksi: { can_view: true, can_manage: canManage, can_import: false, can_export: false },
      },
    ],
  }
}

function DashboardProbe() {
  const { user, activeAsrama, activeAsramaId, menus, can, selectAsrama } = useAuth()
  return (
    <div>
      <p>Pengguna: {user?.nama}</p>
      <p>Asrama: {activeAsrama?.nama}</p>
      <p>ID: {activeAsramaId}</p>
      <p>Menu: {menus.map((item) => item.label).join(', ')}</p>
      <p>Bisa kelola berita: {can('berita', 'can_manage') ? 'ya' : 'tidak'}</p>
      <button type="button" onClick={() => selectAsrama('a2')}>
        Pilih Asrama Putri
      </button>
    </div>
  )
}

function renderApp(path = '/dashboard', content: React.ReactNode = <DashboardProbe />) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return {
    queryClient,
    ...render(
      <QueryClientProvider client={queryClient}>
        <AuthProvider>
          <MemoryRouter initialEntries={[path]}>
            <Routes>
              <Route path="/login" element={<p>Halaman login</p>} />
              <Route element={<RequireAuth />}>
                <Route path="/dashboard" element={content} />
              </Route>
            </Routes>
          </MemoryRouter>
        </AuthProvider>
      </QueryClientProvider>,
    ),
  }
}

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  window.localStorage.clear()
})

describe('AuthProvider & guard', () => {
  it('mengarahkan ke login saat /me mengembalikan 401', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValue(
          jsonResponse({ error: { code: 'UNAUTHORIZED', message: 'Sesi berakhir.' } }, 401),
        ),
    )
    renderApp()

    expect(await screen.findByText('Halaman login')).toBeInTheDocument()
  })

  it('memuat sesi, memilih asrama pertama, dan mengganti asrama membersihkan cache', async () => {
    const user = userEvent.setup()
    const menuHeaders: Array<string | null> = []
    vi.stubGlobal(
      'fetch',
      vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/me')) return Promise.resolve(jsonResponse({ data: regularUser }))
        if (url.endsWith('/me/asramas')) {
          return Promise.resolve(jsonResponse({ data: { is_super_admin: false, asramas } }))
        }
        if (url.endsWith('/me/menus')) {
          const header = new Headers(init?.headers).get('X-Asrama-Id')
          menuHeaders.push(header)
          return Promise.resolve(jsonResponse({ data: menuData(header === 'a1') }))
        }
        return Promise.resolve(jsonResponse({ data: null }))
      }),
    )
    const { queryClient } = renderApp()
    queryClient.setQueryData(['tagihan', 'a1'], { rahasia: true })

    expect(await screen.findByText('Pengguna: Ahmad')).toBeInTheDocument()
    expect(await screen.findByText('Asrama: Asrama Putra')).toBeInTheDocument()
    expect(screen.getByText('Bisa kelola berita: ya')).toBeInTheDocument()
    expect(menuHeaders[0]).toBe('a1')

    await user.click(screen.getByRole('button', { name: 'Pilih Asrama Putri' }))

    expect(await screen.findByText('Asrama: Asrama Putri')).toBeInTheDocument()
    await waitFor(() => expect(menuHeaders).toContain('a2'))
    expect(queryClient.getQueryData(['tagihan', 'a1'])).toBeUndefined()
    expect(window.localStorage.getItem('askep.active-asrama')).toBe('a2')
  })

  it('menampilkan identitas Super Admin dan opsi Semua Asrama tanpa pilihan role', async () => {
    const menuHeaders: Array<string | null> = []
    vi.stubGlobal(
      'fetch',
      vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/me')) {
          return Promise.resolve(jsonResponse({ data: { ...regularUser, is_super_admin: true } }))
        }
        if (url.endsWith('/me/asramas')) {
          return Promise.resolve(
            jsonResponse({
              data: {
                is_super_admin: true,
                asramas: asramas.map((item) => ({
                  ...item,
                  role_id: null,
                  role_nama: null,
                  role_slug: null,
                })),
              },
            }),
          )
        }
        if (url.endsWith('/me/menus')) {
          menuHeaders.push(new Headers(init?.headers).get('X-Asrama-Id'))
          return Promise.resolve(jsonResponse({ data: menuData(true) }))
        }
        return Promise.resolve(jsonResponse({ data: null }))
      }),
    )
    renderApp(
      '/dashboard',
      <>
        <ActiveAsramaPicker />
        <DashboardProbe />
      </>,
    )

    expect(await screen.findByText('Menu: Dashboard, Berita')).toBeInTheDocument()
    expect(menuHeaders[0]).toBeNull()
    expect(await screen.findByText('Super Admin')).toBeInTheDocument()
    const select = await screen.findByLabelText('Asrama aktif')
    expect(select).toHaveValue('')
    expect(screen.getByRole('option', { name: 'Semua Asrama' })).toBeInTheDocument()
    expect(screen.queryByRole('option', { name: /Pengelola/ })).not.toBeInTheDocument()
  })
})
