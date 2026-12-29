import { flexRender } from '@tanstack/react-table'
import {
  getCoreRowModel,
  useLegacyTable as useReactTable,
  type LegacyColumnDef as ColumnDef,
} from '@tanstack/react-table/legacy'
import { ChevronLeft, ChevronRight, Clock } from 'lucide-react'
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

import type { Tamu, TamuListMeta } from '../api'

type TamuTableProps = {
  items: Tamu[]
  meta: TamuListMeta
  page: number
  perPage: number
  canWrite: boolean
  showAsrama?: boolean
  onPageChange: (page: number) => void
  onCheckOut: (item: Tamu) => void
}

export function TamuTable({
  items,
  meta,
  page,
  perPage,
  canWrite,
  showAsrama = false,
  onPageChange,
  onCheckOut,
}: TamuTableProps) {
  const columns = useMemo<ColumnDef<Tamu>[]>(() => {
    const base: ColumnDef<Tamu>[] = [
      {
        id: 'tamu',
        header: 'Tamu',
        cell: ({ row }) => (
          <div className="flex max-w-xs flex-col gap-1">
            <span className="font-semibold">{row.original.nama}</span>
            <span className="text-xs text-muted-foreground">{row.original.no_hp}</span>
            {showAsrama && row.original.asrama_nama ? (
              <span className="text-xs text-muted-foreground">{row.original.asrama_nama}</span>
            ) : null}
          </div>
        ),
      },
      {
        id: 'asal',
        header: 'Asal',
        cell: ({ row }) => <span className="text-sm">{row.original.asal}</span>,
      },
      {
        id: 'tujuan',
        header: 'Tujuan',
        cell: ({ row }) => (
          <span className="block max-w-xs text-sm whitespace-pre-line">{row.original.tujuan}</span>
        ),
      },
      {
        id: 'warga',
        header: 'Warga dituju',
        cell: ({ row }) => (
          <span className="text-sm">
            {row.original.warga_nama || <span className="text-muted-foreground">Tidak ada</span>}
          </span>
        ),
      },
      {
        id: 'masuk',
        header: 'Jam masuk',
        cell: ({ row }) => (
          <span className="text-sm whitespace-nowrap">
            {formatTanggalWaktu(row.original.waktu_masuk)}
          </span>
        ),
      },
      {
        id: 'keluar',
        header: 'Jam keluar',
        cell: ({ row }) =>
          row.original.waktu_keluar ? (
            <span className="text-sm whitespace-nowrap">
              {formatTanggalWaktu(row.original.waktu_keluar)}
            </span>
          ) : (
            <Badge variant="secondary">Belum keluar</Badge>
          ),
      },
      {
        id: 'aksi',
        header: 'Aksi',
        cell: ({ row }) => {
          if (!canWrite) {
            return <span className="text-xs text-muted-foreground">Hanya lihat</span>
          }
          const sudahKeluar = Boolean(row.original.waktu_keluar)
          return (
            <Button
              type="button"
              variant="outline"
              size="xs"
              onClick={() => onCheckOut(row.original)}
              aria-label={`${sudahKeluar ? 'Ubah jam keluar' : 'Isi jam keluar'} untuk ${row.original.nama}`}
            >
              <Clock aria-hidden="true" />
              {sudahKeluar ? 'Ubah jam keluar' : 'Isi jam keluar'}
            </Button>
          )
        },
      },
    ]
    return base
  }, [canWrite, onCheckOut, showAsrama])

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
          <EmptyTitle>Belum ada tamu</EmptyTitle>
          <EmptyDescription>
            Belum ada catatan tamu yang sesuai dengan filter tanggal pada asrama aktif ini.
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
