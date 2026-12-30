import { flexRender } from '@tanstack/react-table'
import {
  getCoreRowModel,
  useLegacyTable as useReactTable,
  type LegacyColumnDef as ColumnDef,
} from '@tanstack/react-table/legacy'
import { ChevronLeft, ChevronRight, Eye, Pencil, Trash2 } from 'lucide-react'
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
import { formatTanggal, formatTanggalWaktu } from '@/lib/format'

import type { Pelanggaran, PelanggaranListMeta } from '../api'
import { formatPelanggaranCount } from '../utils'

type PelanggaranTableProps = {
  items: Pelanggaran[]
  meta: PelanggaranListMeta
  page: number
  perPage: number
  canWrite: boolean
  showAsrama?: boolean
  onPageChange: (page: number) => void
  onViewDetail: (item: Pelanggaran) => void
  onEdit: (item: Pelanggaran) => void
  onDelete: (item: Pelanggaran) => void
}

export function PelanggaranTable({
  items,
  meta,
  page,
  perPage,
  canWrite,
  showAsrama = false,
  onPageChange,
  onViewDetail,
  onEdit,
  onDelete,
}: PelanggaranTableProps) {
  const columns = useMemo<ColumnDef<Pelanggaran>[]>(() => {
    const base: ColumnDef<Pelanggaran>[] = [
      {
        id: 'pelanggaran',
        header: 'Pelanggaran',
        cell: ({ row }) => (
          <div className="flex max-w-sm flex-col gap-1">
            <span className="font-semibold">{row.original.jenis}</span>
            <span className="line-clamp-2 text-xs text-muted-foreground">
              {row.original.deskripsi}
            </span>
            {showAsrama && row.original.asrama_nama ? (
              <span className="text-xs text-muted-foreground">{row.original.asrama_nama}</span>
            ) : null}
          </div>
        ),
      },
      {
        id: 'warga',
        header: 'Warga',
        cell: ({ row }) => (
          <span className="text-sm font-medium">{row.original.warga_nama || '—'}</span>
        ),
      },
      {
        id: 'tanggal',
        header: 'Tanggal',
        cell: ({ row }) => <span className="text-sm">{formatTanggal(row.original.tanggal)}</span>,
      },
      {
        id: 'sanksi',
        header: 'Sanksi',
        cell: ({ row }) => (
          <span className="line-clamp-2 max-w-xs text-sm text-muted-foreground">
            {row.original.sanksi || 'Tidak ada sanksi'}
          </span>
        ),
      },
      {
        id: 'dicatat',
        header: 'Dicatat',
        cell: ({ row }) => (
          <div className="flex flex-col gap-1">
            <span className="text-sm font-medium">{row.original.dicatat_oleh_nama || '—'}</span>
            <span className="text-xs text-muted-foreground">
              {formatTanggalWaktu(row.original.created_at)}
            </span>
          </div>
        ),
      },
      {
        id: 'aksi',
        header: 'Aksi',
        cell: ({ row }) => (
          <div className="flex flex-wrap items-center gap-2">
            <Button
              type="button"
              variant="outline"
              size="xs"
              onClick={() => onViewDetail(row.original)}
              aria-label={`Lihat detail pelanggaran ${row.original.jenis}`}
            >
              <Eye aria-hidden="true" />
              Detail
            </Button>
            {canWrite ? (
              <>
                <Button
                  type="button"
                  variant="outline"
                  size="xs"
                  onClick={() => onEdit(row.original)}
                  aria-label={`Ubah pelanggaran ${row.original.jenis}`}
                >
                  <Pencil aria-hidden="true" />
                  Ubah
                </Button>
                <Button
                  type="button"
                  variant="destructive"
                  size="xs"
                  onClick={() => onDelete(row.original)}
                  aria-label={`Hapus pelanggaran ${row.original.jenis}`}
                >
                  <Trash2 aria-hidden="true" />
                  Hapus
                </Button>
              </>
            ) : null}
          </div>
        ),
      },
    ]
    return base
  }, [canWrite, onDelete, onEdit, onViewDetail, showAsrama])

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
          <EmptyTitle>Belum ada pelanggaran</EmptyTitle>
          <EmptyDescription>
            Belum ada catatan pelanggaran yang sesuai dengan filter pada asrama aktif ini.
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
          Menampilkan {formatPelanggaranCount(start)}–{formatPelanggaranCount(end)} dari{' '}
          {formatPelanggaranCount(meta.total)} data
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
            {formatPelanggaranCount(page)} / {formatPelanggaranCount(totalPages)}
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
