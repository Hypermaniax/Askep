import { flexRender } from '@tanstack/react-table'
import {
  getCoreRowModel,
  useLegacyTable as useReactTable,
  type LegacyColumnDef as ColumnDef,
} from '@tanstack/react-table/legacy'
import { ChevronLeft, ChevronRight, Eye, Pencil, RefreshCw } from 'lucide-react'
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

import type { Pengaduan, PengaduanListMeta } from '../api'
import { formatPengaduanCount } from '../utils'
import { PengaduanStatusBadge } from './PengaduanStatusBadge'

type PengaduanTableProps = {
  items: Pengaduan[]
  meta: PengaduanListMeta
  page: number
  perPage: number
  canWrite: boolean
  showAsrama?: boolean
  onPageChange: (page: number) => void
  onViewDetail: (item: Pengaduan) => void
  onEdit: (item: Pengaduan) => void
  onChangeStatus: (item: Pengaduan) => void
}

export function PengaduanTable({
  items,
  meta,
  page,
  perPage,
  canWrite,
  showAsrama = false,
  onPageChange,
  onViewDetail,
  onEdit,
  onChangeStatus,
}: PengaduanTableProps) {
  const columns = useMemo<ColumnDef<Pengaduan>[]>(() => {
    const base: ColumnDef<Pengaduan>[] = [
      {
        id: 'pengaduan',
        header: 'Pengaduan',
        cell: ({ row }) => (
          <div className="flex max-w-sm flex-col gap-1.5">
            <span className="font-semibold">{row.original.judul}</span>
            <div className="flex flex-wrap items-center gap-1.5">
              <Badge variant="neutral">{row.original.kategori}</Badge>
              {row.original.foto_url ? <Badge variant="outline">Ada foto</Badge> : null}
            </div>
            <span className="text-xs text-muted-foreground">
              {row.original.kamar_kode ? `Kamar ${row.original.kamar_kode}` : 'Tanpa kamar'}
              {showAsrama && row.original.asrama_nama ? ` · ${row.original.asrama_nama}` : ''}
            </span>
          </div>
        ),
      },
      {
        id: 'status',
        header: 'Status',
        cell: ({ row }) => <PengaduanStatusBadge status={row.original.status} />,
      },
      {
        id: 'pelapor',
        header: 'Pelapor',
        cell: ({ row }) => (
          <div className="flex flex-col gap-1">
            <span className="text-sm font-medium">{row.original.dilaporkan_oleh_nama || '—'}</span>
            <span className="text-xs text-muted-foreground">
              {formatTanggalWaktu(row.original.created_at)}
            </span>
          </div>
        ),
      },
      {
        id: 'penanganan',
        header: 'Penanganan',
        cell: ({ row }) => (
          <div className="flex flex-col gap-1">
            <span className="text-sm font-medium">
              {row.original.ditangani_oleh_nama || 'Belum ditangani'}
            </span>
            <span className="text-xs text-muted-foreground">
              {row.original.tanggapan ? 'Sudah ditanggapi' : 'Belum ada tanggapan'}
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
              aria-label={`Lihat detail pengaduan ${row.original.judul}`}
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
                  aria-label={`Ubah pengaduan ${row.original.judul}`}
                >
                  <Pencil aria-hidden="true" />
                  Ubah
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="xs"
                  onClick={() => onChangeStatus(row.original)}
                  aria-label={`Ubah status pengaduan ${row.original.judul}`}
                >
                  <RefreshCw aria-hidden="true" />
                  Ubah status
                </Button>
              </>
            ) : null}
          </div>
        ),
      },
    ]
    return base
  }, [canWrite, onChangeStatus, onEdit, onViewDetail, showAsrama])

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
          <EmptyTitle>Belum ada pengaduan</EmptyTitle>
          <EmptyDescription>
            Belum ada pengaduan yang sesuai dengan filter pada asrama aktif ini.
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
          Menampilkan {formatPengaduanCount(start)}–{formatPengaduanCount(end)} dari{' '}
          {formatPengaduanCount(meta.total)} data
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
            {formatPengaduanCount(page)} / {formatPengaduanCount(totalPages)}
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
