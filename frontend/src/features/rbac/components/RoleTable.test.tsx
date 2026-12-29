import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'

import type { Role } from '../api'
import { RoleTable } from './RoleTable'

const roles: Role[] = [
  {
    id: 'r1',
    asrama_id: 'a1',
    nama: 'Pengelola',
    slug: 'pengelola',
    deskripsi: 'Pengelola asrama',
    is_locked: false,
  },
  {
    id: 'r2',
    asrama_id: null,
    nama: 'Super Admin',
    slug: 'super_admin',
    deskripsi: 'Role global',
    is_locked: true,
  },
]

describe('RoleTable', () => {
  it('tidak menampilkan aksi ubah/hapus untuk role terkunci', () => {
    render(
      <MemoryRouter>
        <RoleTable
          items={roles}
          canManage
          onEdit={vi.fn()}
          onDelete={vi.fn()}
          onAccess={vi.fn()}
          onMembers={vi.fn()}
        />
      </MemoryRouter>,
    )

    expect(screen.getByRole('button', { name: 'Ubah Pengelola' })).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Hapus Pengelola' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Ubah Super Admin' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Hapus Super Admin' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Atur akses Super Admin' })).not.toBeInTheDocument()
    expect(screen.getByText('Role sistem (baca saja)')).toBeInTheDocument()
  })
})
