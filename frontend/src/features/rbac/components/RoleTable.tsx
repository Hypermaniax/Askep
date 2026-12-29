import { KeyRound, Pencil, Trash2, Users } from 'lucide-react'
import { useMemo } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { DataTable, type DataTableColumn } from '@/components/ui/data-table'

import type { Role } from '../api'

type RoleTableProps = {
  items: Role[]
  canManage: boolean
  onEdit: (role: Role) => void
  onDelete: (role: Role) => void
  onAccess: (role: Role) => void
  onMembers: (role: Role) => void
}

export function RoleTable({
  items,
  canManage,
  onEdit,
  onDelete,
  onAccess,
  onMembers,
}: RoleTableProps) {
  const columns = useMemo<DataTableColumn<Role>[]>(() => {
    return [
      {
        accessorKey: 'nama',
        header: 'Role',
        cell: ({ row }) => (
          <div className="flex flex-col gap-1">
            <div className="flex flex-wrap items-center gap-2">
              <span className="font-semibold">{row.original.nama}</span>
              {row.original.is_locked ? <Badge variant="secondary">Terkunci</Badge> : null}
            </div>
            <code className="w-fit rounded-base border border-border bg-muted px-1.5 py-0.5 text-[11px] text-muted-foreground">
              {row.original.slug}
            </code>
          </div>
        ),
      },
      {
        accessorKey: 'deskripsi',
        header: 'Deskripsi',
        cell: ({ row }) => (
          <span className="block max-w-md text-sm text-muted-foreground">
            {row.original.deskripsi || 'Belum ada deskripsi.'}
          </span>
        ),
      },
      {
        id: 'aksi',
        header: 'Aksi',
        cell: ({ row }) => {
          if (row.original.is_locked) {
            return <span className="text-xs text-muted-foreground">Role sistem (baca saja)</span>
          }

          return (
            <div className="flex flex-wrap items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="xs"
                onClick={() => onAccess(row.original)}
                aria-label={`Atur akses ${row.original.nama}`}
              >
                <KeyRound aria-hidden="true" />
                Atur akses
              </Button>
              <Button
                type="button"
                variant="outline"
                size="xs"
                onClick={() => onMembers(row.original)}
                aria-label={`Anggota ${row.original.nama}`}
              >
                <Users aria-hidden="true" />
                Anggota
              </Button>
              {canManage ? (
                <>
                  <Button
                    type="button"
                    variant="neutral"
                    size="xs"
                    onClick={() => onEdit(row.original)}
                    aria-label={`Ubah ${row.original.nama}`}
                  >
                    <Pencil aria-hidden="true" />
                    Ubah
                  </Button>
                  <Button
                    type="button"
                    variant="destructive"
                    size="xs"
                    onClick={() => onDelete(row.original)}
                    aria-label={`Hapus ${row.original.nama}`}
                  >
                    <Trash2 aria-hidden="true" />
                    Hapus
                  </Button>
                </>
              ) : null}
            </div>
          )
        },
      },
    ]
  }, [canManage, onAccess, onDelete, onEdit, onMembers])

  return (
    <DataTable
      data={items}
      columns={columns}
      getRowId={(role) => role.id}
      filterText={(role) => [role.nama, role.slug, role.deskripsi].join(' ')}
      searchLabel="Cari role"
      searchPlaceholder="Cari nama, slug, atau deskripsi role…"
      emptyTitle="Belum ada role"
      emptyDescription="Tambahkan role untuk mengatur akses menu di asrama ini."
    />
  )
}
