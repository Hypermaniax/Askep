import { flexRender } from '@tanstack/react-table'
import {
  getCoreRowModel,
  useLegacyTable as useReactTable,
  type LegacyColumnDef as ColumnDef,
} from '@tanstack/react-table/legacy'
import { ChevronLeft, ChevronRight, Pencil, Trash2 } from 'lucide-react'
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

import type { Inventaris, InventarisListMeta } from '../api'
import { InventarisKondisiBadge } from './InventarisKondisiBadge'

const numberFormatter = new Intl.NumberFormat('id-ID')

type InventarisTableProps = {
  items: Inventaris[]
  meta: InventarisListMeta
  page: number
  perPage: number
  canWrite: boolean
  showAsrama?: boolean
  onPageChange: (page: number) => void
  onEdit: (item: Inventaris) => void
  onDelete: (item: Inventaris) => void
}

export function InventarisTable({
  items,
  meta,
  page,
  perPage,
  canWrite,
  showAsrama = false,
  onPageChange,
  onEdit,
  onDelete,
}: InventarisTableProps) {
  const columns = useMemo<ColumnDef<Inventaris>[]>(() => {
    const base: ColumnDef<Inventaris>[] = [
      {
        id: 'barang',
        header: 'Barang / fasilitas',
        cell: ({ row }) => (
          <div className="flex max-w-sm flex-col gap-1">
            <span className="font-semibold">{row.original.nama}</span>
            <span className="text-xs text-muted-foreground">{row.original.kategori}</span>
            {row.original.catatan ? (
              <span className="text-xs text-muted-foreground">{row.original.catatan}</span>
            ) : null}
          </div>
        ),
      },
      {
        id: 'lokasi',
        header: 'Lokasi',
        cell: ({ row }) => (
          <div className="flex flex-col gap-1">
            <span className="text-sm font-medium">
              {row.original.kamar_id ? `Kamar ${row.original.kamar_kode}` : 'Fasilitas umum'}
            </span>
            {showAsrama && row.original.asrama_nama ? (
              <span className="text-xs text-muted-foreground">{row.original.asrama_nama}</span>
            ) : null}
          </div>
        ),
      },
      {
        id: 'jumlah',
        header: 'Jumlah',
        cell: ({ row }) => (
          <span className="text-sm font-medium">
            {numberFormatter.format(row.original.jumlah)} unit
          </span>
        ),
      },
      {
        id: 'kondisi',
        header: 'Kondisi',
        cell: ({ row }) => <InventarisKondisiBadge kondisi={row.original.kondisi} />,
      },
      {
        id: 'aksi',
        header: 'Aksi',
        cell: ({ row }) => (
          <div className="flex flex-wrap items-center gap-2">
            {canWrite ? (
              <>
                <Button
                  type="button"
                  variant="outline"
                  size="xs"
                  onClick={() => onEdit(row.original)}
                  aria-label={`Ubah inventaris ${row.original.nama}`}
                >
                  <Pencil aria-hidden="true" />
                  Ubah
                </Button>
                <Button
                  type="button"
                  variant="destructive"
                  size="xs"
                  onClick={() => onDelete(row.original)}
                  aria-label={`Hapus inventaris ${row.original.nama}`}
                >
                  <Trash2 aria-hidden="true" />
                  Hapus
                </Button>
              </>
            ) : (
              <span className="text-xs text-muted-foreground">Hanya lihat</span>
            )}
          </div>
        ),
      },
    ]
    return base
  }, [canWrite, onDelete, onEdit, showAsrama])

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
          <EmptyTitle>Belum ada inventaris</EmptyTitle>
          <EmptyDescription>
            Belum ada inventaris atau fasilitas yang sesuai dengan filter pada asrama aktif ini.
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
