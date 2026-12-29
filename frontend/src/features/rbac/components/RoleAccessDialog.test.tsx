import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { AuthContext, type AuthContextValue } from '@/lib/auth-context'

import type { Role } from '../api'
import { RoleAccessDialog } from './RoleAccessDialog'

const role: Role = {
  id: 'r1',
  asrama_id: 'a1',
  nama: 'Pengelola',
  slug: 'pengelola',
  deskripsi: 'Pengelola asrama',
  is_locked: false,
}

const authValue: AuthContextValue = {
  user: null,
  isLoading: false,
  authError: null,
  refetchAuth: () => undefined,
  isSuperAdmin: false,
  asramas: [],
  asramasLoading: false,
  asramasError: null,
  activeAsramaId: 'a1',
  activeAsrama: null,
  selectAsrama: () => undefined,
  menus: [],
  menusLoading: false,
  menusError: null,
  allAsrama: false,
  can: () => true,
}

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('RoleAccessDialog', () => {
  it('menyembunyikan Manajemen Pengguna, membatasi audit, dan menyimpan matriks akses', async () => {
    const user = userEvent.setup()
    const onOpenChange = vi.fn()
    const savedBodies: Array<{ menus: Array<Record<string, unknown>> }> = []

    vi.stubGlobal(
      'fetch',
      vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        if (url.endsWith('/roles/r1/menus') && (init?.method ?? 'GET') === 'GET') {
          return Promise.resolve(
            jsonResponse({
              data: {
                role,
                menus: [
                  {
                    menu_id: 'm1',
                    kode: 'dashboard',
                    label: 'Dashboard',
                    path: '/dashboard',
                    ikon: null,
                    urutan: 1,
                    is_active: true,
                    can_view: true,
                    can_manage: false,
                    can_import: false,
                    can_export: false,
                  },
                  {
                    menu_id: 'm2',
                    kode: 'audit',
                    label: 'Audit',
                    path: '/audit',
                    ikon: null,
                    urutan: 2,
                    is_active: true,
                    can_view: true,
                    can_manage: false,
                    can_import: false,
                    can_export: false,
                  },
                  {
                    menu_id: 'm3',
                    kode: 'pengaturan.pengguna',
                    label: 'Manajemen Pengguna',
                    path: '/settings/users',
                    ikon: null,
                    urutan: 3,
                    is_active: true,
                    can_view: true,
                    can_manage: true,
                    can_import: false,
                    can_export: false,
                  },
                ],
              },
            }),
          )
        }
        if (url.endsWith('/roles/r1/menus') && init?.method === 'PUT') {
          savedBodies.push(
            JSON.parse(String(init.body)) as { menus: Array<Record<string, unknown>> },
          )
          return Promise.resolve(jsonResponse({ data: { status: 'updated' } }))
        }
        return Promise.resolve(jsonResponse({ data: null }))
      }),
    )

    render(
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <AuthContext.Provider value={authValue}>
          <RoleAccessDialog role={role} open canManage onOpenChange={onOpenChange} />
        </AuthContext.Provider>
      </QueryClientProvider>,
    )

    const manageDashboard = await screen.findByRole('checkbox', { name: 'Kelola Dashboard' })
    expect(screen.queryByText('Manajemen Pengguna')).not.toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: 'Kelola Audit' })).toBeDisabled()
    expect(screen.getByRole('checkbox', { name: 'Impor Audit' })).toBeDisabled()

    await user.click(manageDashboard)
    expect(screen.getByRole('checkbox', { name: 'Lihat Dashboard' })).toBeChecked()

    await user.click(screen.getByRole('button', { name: 'Simpan akses' }))

    await waitFor(() => expect(savedBodies).toHaveLength(1))
    const saved = savedBodies[0]
    expect(saved?.menus).toEqual(
      expect.arrayContaining([
        {
          menu_id: 'm1',
          can_view: true,
          can_manage: true,
          can_import: false,
          can_export: false,
        },
      ]),
    )
    expect(saved?.menus.some((item) => item.menu_id === 'm3')).toBe(false)
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })
})
