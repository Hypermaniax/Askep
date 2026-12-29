import { flexRender } from '@tanstack/react-table'
import {
  getCoreRowModel,
  useLegacyTable as useReactTable,
  type LegacyColumnDef as ColumnDef,
} from '@tanstack/react-table/legacy'
import { ChevronLeft, ChevronRight, Eye } from 'lucide-react'
import { useMemo } from 'react'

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
import { formatPublishedAt, formatRupiah } from '@/lib/format'

import type { ListMeta, Pembayaran } from '../api'
import { PembayaranStatusBadge } from './PembayaranStatusBadge'

type PembayaranTableProps = {
  items: Pembayaran[]
  meta: ListMeta
  page: number
  perPage: number
  onPageChange: (page: number) => void
  onOpenDetail: (item: Pembayaran) => void
}

export function PembayaranTable({
  items,
  meta,
  page,
  perPage,
  onPageChange,
  onOpenDetail,
}: PembayaranTableProps) {
  const columns = useMemo<ColumnDef<Pembayaran>[]>(
    () => [
      {
        id: 'warga',
        header: 'Warga',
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
        id: 'kamar',
        header: 'Kamar',
        cell: ({ row }) => <span>{row.original.kamar_kode || '-'}</span>,
      },
      {
        id: 'periode',
        header: 'Periode',
        cell: ({ row }) => <span className="font-medium">{row.original.periode}</span>,
      },
      {
        id: 'nominal',
        header: 'Nominal',
        cell: ({ row }) => (
          <span className="font-medium">{formatRupiah(row.original.nominal)}</span>
        ),
      },
      {
        id: 'status',
        header: 'Status',
        cell: ({ row }) => <PembayaranStatusBadge status={row.original.status} />,
      },
      {
        id: 'diunggah',
        header: 'Diunggah',
        cell: ({ row }) => (
          <span className="text-sm">{formatPublishedAt(row.original.created_at)}</span>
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
            aria-label={`Lihat detail pembayaran ${row.original.user_nama} periode ${row.original.periode}`}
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
          <EmptyTitle>Belum ada pembayaran</EmptyTitle>
          <EmptyDescription>
            Belum ada pembayaran yang sesuai dengan filter pada asrama aktif ini.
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
