import { flexRender } from '@tanstack/react-table'
import {
  getCoreRowModel,
  useLegacyTable as useReactTable,
  type LegacyColumnDef as ColumnDef,
} from '@tanstack/react-table/legacy'
import { ChevronLeft, ChevronRight, Eye } from 'lucide-react'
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
import { formatPublishedAt } from '@/lib/format'

import type { Pendaftaran, PendaftaranListMeta } from '../api'
import { JENIS_ASRAMA_LABEL } from '../constants'
import { PendaftaranStatusBadge } from './PendaftaranStatusBadge'

type PendaftaranTableProps = {
  items: Pendaftaran[]
  meta: PendaftaranListMeta
  page: number
  perPage: number
  onPageChange: (page: number) => void
  onOpenDetail: (item: Pendaftaran) => void
}

export function PendaftaranTable({
  items,
  meta,
  page,
  perPage,
  onPageChange,
  onOpenDetail,
}: PendaftaranTableProps) {
  const columns = useMemo<ColumnDef<Pendaftaran>[]>(
    () => [
      {
        id: 'pemohon',
        header: 'Pemohon',
        cell: ({ row }) => (
          <div className="flex max-w-xs flex-col gap-1">
            <span className="font-semibold">{row.original.user_nama}</span>
            <span className="truncate text-xs text-muted-foreground">
              {row.original.user_email}
            </span>
          </div>
        ),
      },
      {
        id: 'asrama',
        header: 'Asrama tujuan',
        cell: ({ row }) => (
          <div className="flex flex-col items-start gap-1">
            <span className="font-medium">{row.original.asrama_nama}</span>
            <Badge variant="outline">
              {JENIS_ASRAMA_LABEL[row.original.asrama_jenis] ?? row.original.asrama_jenis}
            </Badge>
          </div>
        ),
      },
      {
        id: 'diajukan',
        header: 'Diajukan',
        cell: ({ row }) => (
          <span className="text-sm">{formatPublishedAt(row.original.created_at)}</span>
        ),
      },
      {
        id: 'status',
        header: 'Status',
        cell: ({ row }) => <PendaftaranStatusBadge status={row.original.status} />,
      },
      {
        id: 'aksi',
        header: 'Aksi',
        cell: ({ row }) => (
          <Button
            type="button"
            variant="outline"
            size="xs"
            onClick={() => onOpenDetail(row.original)}
            aria-label={`Lihat detail pendaftaran ${row.original.user_nama}`}
          >
            <Eye aria-hidden="true" />
            Detail
          </Button>
        ),
      },
    ],
    [onOpenDetail],
  )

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
          <EmptyTitle>Belum ada pendaftaran</EmptyTitle>
          <EmptyDescription>
            Belum ada pendaftaran yang sesuai dengan filter pada asrama aktif ini.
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
          Menampilkan {start}–{end} dari {meta.total} data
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
