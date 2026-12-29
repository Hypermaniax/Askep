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
import { formatTanggal } from '@/lib/format'

import type { Warga, WargaListMeta } from '../api'
import { WargaStatusBadge } from './WargaStatusBadge'

type WargaTableProps = {
  items: Warga[]
  meta: WargaListMeta
  page: number
  perPage: number
  onPageChange: (page: number) => void
  onOpenDetail: (item: Warga) => void
}

export function WargaTable({
  items,
  meta,
  page,
  perPage,
  onPageChange,
  onOpenDetail,
}: WargaTableProps) {
  const columns = useMemo<ColumnDef<Warga>[]>(
    () => [
      {
        id: 'nama',
        header: 'Nama',
        cell: ({ row }) => (
          <div className="flex max-w-xs flex-col gap-1">
            <div className="flex flex-wrap items-center gap-2">
              <span className="font-semibold">{row.original.nama}</span>
              {!row.original.is_active ? <Badge variant="destructive">Akun nonaktif</Badge> : null}
            </div>
            <span className="truncate text-xs text-muted-foreground">{row.original.email}</span>
          </div>
        ),
      },
      {
        id: 'kamar',
        header: 'Kamar',
        cell: ({ row }) =>
          row.original.kamar_id ? (
            <span className="font-medium">{row.original.kamar_kode}</span>
          ) : (
            <Badge variant="warning">Belum ditempatkan</Badge>
          ),
      },
      {
        id: 'status',
        header: 'Status',
        cell: ({ row }) => <WargaStatusBadge status={row.original.status} />,
      },
      {
        id: 'masuk',
        header: 'Masuk',
        cell: ({ row }) => (
          <span className="text-sm">{formatTanggal(row.original.check_in_at)}</span>
        ),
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
            aria-label={`Lihat detail warga ${row.original.nama}`}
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
          <EmptyTitle>Belum ada data warga</EmptyTitle>
          <EmptyDescription>
            Belum ada warga yang sesuai dengan filter pada asrama aktif ini.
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
