import { useMemo } from 'react'

import { Badge } from '@/components/ui/badge'
import { DataTable, type DataTableColumn } from '@/components/ui/data-table'
import { Switch } from '@/components/ui/switch'

import type { MenuItem } from '../api'
import { buildMenuRows, type MenuDisplayRow } from '../utils'

type MenuTableProps = {
  items: MenuItem[]
  canManage: boolean
  pendingId: string | null
  onToggle: (item: MenuDisplayRow, active: boolean) => void
}

export function MenuTable({ items, canManage, pendingId, onToggle }: MenuTableProps) {
  const rows = useMemo(() => buildMenuRows(items), [items])

  const columns = useMemo<DataTableColumn<MenuDisplayRow>[]>(
    () => [
      {
        accessorKey: 'groupLabel',
        header: 'Grup',
        cell: ({ row }) => (
          <span className="text-sm text-muted-foreground">{row.original.groupLabel}</span>
        ),
      },
      {
        accessorKey: 'label',
        header: 'Menu',
        cell: ({ row }) => (
          <div className="flex flex-wrap items-center gap-2">
            <span className={row.original.kind === 'group' ? 'font-semibold' : 'font-medium'}>
              {row.original.label}
            </span>
            {row.original.kind === 'group' ? <Badge variant="outline">Grup</Badge> : null}
          </div>
        ),
      },
      {
        accessorKey: 'kode',
        header: 'Kode',
        cell: ({ row }) => (
          <code className="rounded-base border border-border bg-muted px-1.5 py-0.5 text-[11px] text-muted-foreground">
            {row.original.kode}
          </code>
        ),
      },
      {
        accessorKey: 'path',
        header: 'Path',
        cell: ({ row }) => (
          <span className="text-xs text-muted-foreground">{row.original.path ?? '—'}</span>
        ),
      },
      {
        id: 'status',
        header: 'Status',
        cell: ({ row }) => (
          <Badge variant={row.original.is_active ? 'success' : 'neutral'}>
            {row.original.is_active ? 'Tampil' : 'Disembunyikan'}
          </Badge>
        ),
      },
      {
        id: 'toggle',
        header: 'Tampilkan',
        cell: ({ row }) => {
          if (!canManage) {
            return <span className="text-xs text-muted-foreground">Hanya baca</span>
          }
          return (
            <div className="flex items-center gap-2">
              <Switch
                id={`menu-toggle-${row.original.id}`}
                aria-label={`Tampilkan menu ${row.original.label}`}
                checked={row.original.is_active}
                disabled={pendingId === row.original.id}
                onCheckedChange={(checked) => onToggle(row.original, checked)}
              />
              {pendingId === row.original.id ? (
                <span className="text-xs text-muted-foreground">Menyimpan…</span>
              ) : null}
            </div>
          )
        },
      },
    ],
    [canManage, onToggle, pendingId],
  )

  return (
    <DataTable
      data={rows}
      columns={columns}
      getRowId={(item) => item.id}
      filterText={(item) =>
        [item.label, item.kode, item.path, item.groupLabel].filter(Boolean).join(' ')
      }
      searchLabel="Cari menu"
      searchPlaceholder="Cari nama, kode, grup, atau path menu…"
      emptyTitle="Belum ada menu"
      emptyDescription="Menu dikelola dari seed backend dan belum termuat."
    />
  )
}
