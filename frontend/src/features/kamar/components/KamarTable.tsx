import { flexRender } from '@tanstack/react-table'
import {
  getCoreRowModel,
  useLegacyTable as useReactTable,
  type LegacyColumnDef as ColumnDef,
} from '@tanstack/react-table/legacy'
import { ChevronLeft, ChevronRight, Eye, Pencil } from 'lucide-react'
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
import { formatKapasitasKamar, isKamarPenuh, kamarSisa } from '@/lib/kamar'

import type { Kamar, KamarListMeta } from '../api'

type KamarTableProps = {
  items: Kamar[]
  meta: KamarListMeta
  page: number
  perPage: number
  canWrite: boolean
  onPageChange: (page: number) => void
  onOpenDetail: (item: Kamar) => void
  onEdit: (item: Kamar) => void
  onToggleActive: (item: Kamar) => void
}

export function KamarTable({
  items,
  meta,
  page,
  perPage,
  canWrite,
  onPageChange,
  onOpenDetail,
  onEdit,
  onToggleActive,
}: KamarTableProps) {
  const columns = useMemo<ColumnDef<Kamar>[]>(() => {
    const base: ColumnDef<Kamar>[] = [
      {
        id: 'kode',
        header: 'Kode kamar',
        cell: ({ row }) => (
          <div className="flex flex-col gap-1">
            <span className="font-semibold">{row.original.kode}</span>
            {row.original.keterangan ? (
              <span className="max-w-xs text-xs text-muted-foreground">
                {row.original.keterangan}
              </span>
            ) : null}
          </div>
        ),
      },
      {
        id: 'kapasitas',
        header: 'Kapasitas',
        cell: ({ row }) => {
          const penuh = isKamarPenuh(row.original)
          const sisa = kamarSisa(row.original)
          return (
            <div className="flex flex-col items-start gap-1">
              <span className="text-sm font-medium">{formatKapasitasKamar(row.original)}</span>
              <Badge variant={penuh ? 'destructive' : 'success'}>
                {penuh ? 'Penuh' : `Sisa ${sisa} tempat`}
              </Badge>
            </div>
          )
        },
      },
      {
        id: 'status',
        header: 'Status',
        cell: ({ row }) => (
          <Badge variant={row.original.is_active ? 'success' : 'neutral'}>
            {row.original.is_active ? 'Aktif' : 'Nonaktif'}
          </Badge>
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
              onClick={() => onOpenDetail(row.original)}
              aria-label={`Lihat detail kamar ${row.original.kode}`}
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
                  aria-label={`Ubah kamar ${row.original.kode}`}
                >
                  <Pencil aria-hidden="true" />
                  Ubah
                </Button>
                <Button
                  type="button"
                  variant={row.original.is_active ? 'destructive' : 'outline'}
                  size="xs"
                  onClick={() => onToggleActive(row.original)}
                  aria-label={`${row.original.is_active ? 'Nonaktifkan' : 'Aktifkan'} kamar ${row.original.kode}`}
                >
                  {row.original.is_active ? 'Nonaktifkan' : 'Aktifkan'}
                </Button>
              </>
            ) : null}
          </div>
        ),
      },
    ]
    return base
  }, [canWrite, onEdit, onOpenDetail, onToggleActive])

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
          <EmptyTitle>Belum ada kamar</EmptyTitle>
          <EmptyDescription>
            Belum ada kamar yang sesuai dengan filter pada asrama aktif ini.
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
