import { flexRender } from '@tanstack/react-table'
import {
  getCoreRowModel,
  useLegacyTable as useReactTable,
  type LegacyColumnDef as ColumnDef,
} from '@tanstack/react-table/legacy'
import { ChevronLeft, ChevronRight } from 'lucide-react'
import { useMemo } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { formatTanggalWaktu } from '@/lib/format'

import type { Pengguna, PenggunaListMeta } from '../api'
import { formatPenggunaCount, labelJenisKelamin, labelStatusPelajar } from '../utils'

type PenggunaTableProps = {
  items: Pengguna[]
  meta: PenggunaListMeta
  page: number
  onPageChange: (page: number) => void
  onResetPassword: (item: Pengguna) => void
  onToggleActive: (item: Pengguna) => void
  onRevokeSessions: (item: Pengguna) => void
}

export function PenggunaTable({
  items,
  meta,
  page,
  onPageChange,
  onResetPassword,
  onToggleActive,
  onRevokeSessions,
}: PenggunaTableProps) {
  const columns = useMemo<ColumnDef<Pengguna>[]>(
    () => [
      {
        id: 'pengguna',
        header: 'Pengguna',
        cell: ({ row }) => (
          <div className="flex max-w-xs flex-col gap-1">
            <div className="flex flex-wrap items-center gap-1.5">
              <span className="text-sm font-semibold">{row.original.nama}</span>
              {row.original.is_super_admin ? <Badge variant="secondary">Super Admin</Badge> : null}
            </div>
            <span className="text-xs break-all text-muted-foreground">{row.original.email}</span>
          </div>
        ),
      },
      {
        id: 'profil',
        header: 'Profil',
        cell: ({ row }) => (
          <div className="flex max-w-xs flex-col gap-0.5 text-xs text-muted-foreground">
            <span className="text-sm text-foreground">{row.original.no_hp || '—'}</span>
            <span>
              {labelJenisKelamin(row.original.jenis_kelamin)} ·{' '}
              {labelStatusPelajar(row.original.status_pelajar)}
            </span>
            <span>{row.original.asal_daerah || '—'}</span>
          </div>
        ),
      },
      {
        id: 'keanggotaan',
        header: 'Keanggotaan',
        cell: ({ row }) => {
          const memberships = row.original.keanggotaan ?? []
          if (memberships.length === 0) {
            return <span className="text-xs text-muted-foreground">Belum ada keanggotaan</span>
          }
          return (
            <div className="flex max-w-xs flex-wrap gap-1">
              {memberships.map((membership) => (
                <Badge
                  key={`${membership.role_id}:${membership.asrama_id ?? 'global'}`}
                  variant={membership.asrama_id === null ? 'secondary' : 'outline'}
                >
                  {membership.asrama_id === null
                    ? `Global · ${membership.role_nama || membership.role_slug}`
                    : `${membership.asrama_nama || 'Asrama'} · ${membership.role_nama || membership.role_slug}`}
                </Badge>
              ))}
            </div>
          )
        },
      },
      {
        id: 'status',
        header: 'Status',
        cell: ({ row }) =>
          row.original.is_active ? (
            <Badge variant="success">Aktif</Badge>
          ) : (
            <Badge variant="destructive">Nonaktif</Badge>
          ),
      },
      {
        id: 'dibuat',
        header: 'Dibuat',
        cell: ({ row }) => (
          <span className="text-sm whitespace-nowrap">
            {formatTanggalWaktu(row.original.created_at) || '—'}
          </span>
        ),
      },
      {
        id: 'aksi',
        header: 'Aksi',
        cell: ({ row }) => (
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              variant="outline"
              size="xs"
              aria-label={`Reset password untuk ${row.original.nama}`}
              onClick={() => onResetPassword(row.original)}
            >
              Reset password
            </Button>
            <Button
              type="button"
              variant={row.original.is_active ? 'destructive' : 'outline'}
              size="xs"
              aria-label={`${row.original.is_active ? 'Nonaktifkan' : 'Aktifkan'} akun ${row.original.nama}`}
              onClick={() => onToggleActive(row.original)}
            >
              {row.original.is_active ? 'Nonaktifkan' : 'Aktifkan'}
            </Button>
            <Button
              type="button"
              variant="outline"
              size="xs"
              aria-label={`Cabut sesi untuk ${row.original.nama}`}
              onClick={() => onRevokeSessions(row.original)}
            >
              Cabut sesi
            </Button>
          </div>
        ),
      },
    ],
    [onResetPassword, onRevokeSessions, onToggleActive],
  )

  const perPage = Math.max(1, meta.per_page)
  const totalPages = Math.max(1, Math.ceil(meta.total / perPage))
  const table = useReactTable({
    data: items,
    columns,
    getRowId: (item) => item.id,
    getCoreRowModel: getCoreRowModel(),
    manualPagination: true,
    pageCount: totalPages,
    state: { pagination: { pageIndex: page - 1, pageSize: perPage } },
  })

  if (items.length === 0) {
    return (
      <Empty>
        <EmptyHeader>
          <EmptyTitle>Belum ada pengguna</EmptyTitle>
          <EmptyDescription>
            Belum ada pengguna yang sesuai dengan filter pencarian pada halaman ini.
          </EmptyDescription>
        </EmptyHeader>
      </Empty>
    )
  }

  const start = meta.total === 0 ? 0 : (page - 1) * perPage + 1
  const end = Math.min(meta.total, page * perPage)

  return (
    <div className="flex flex-col gap-4">
      <div className="overflow-hidden rounded-base border-2 border-border bg-card">
        <Table>
          <TableHeader>
            {table.getHeaderGroups().map((headerGroup) => (
              <TableRow key={headerGroup.id} className="hover:bg-transparent">
                {headerGroup.headers.map((header) => (
                  <TableHead key={header.id}>
                    {header.isPlaceholder
                      ? null
                      : flexRender(header.column.columnDef.header, header.getContext())}
                  </TableHead>
                ))}
              </TableRow>
            ))}
          </TableHeader>
          <TableBody>
            {table.getRowModel().rows.map((row) => (
              <TableRow key={row.id}>
                {row.getVisibleCells().map((cell) => (
                  <TableCell key={cell.id}>
                    {flexRender(cell.column.columnDef.cell, cell.getContext())}
                  </TableCell>
                ))}
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-xs text-muted-foreground">
          Menampilkan {start}–{end} dari {formatPenggunaCount(meta.total)} data
        </p>
        <div className="flex items-center gap-2">
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => onPageChange(page - 1)}
            disabled={page <= 1}
          >
            <ChevronLeft aria-hidden="true" />
            Sebelumnya
          </Button>
          <span className="text-xs font-semibold">
            {page} / {totalPages}
          </span>
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => onPageChange(page + 1)}
            disabled={page >= totalPages}
          >
            Berikutnya
            <ChevronRight aria-hidden="true" />
          </Button>
        </div>
      </div>
    </div>
  )
}
