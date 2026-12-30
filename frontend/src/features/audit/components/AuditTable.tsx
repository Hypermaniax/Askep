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
import { formatTanggalWaktu } from '@/lib/format'

import type { AuditLog, AuditLogListMeta } from '../api'
import {
  formatAuditCount,
  getAuditActorLabel,
  getAuditAsramaLabel,
  summarizeAuditDetail,
} from '../utils'

type AuditTableProps = {
  items: AuditLog[]
  meta: AuditLogListMeta
  page: number
  onPageChange: (page: number) => void
  onViewDetail: (log: AuditLog) => void
}

export function AuditTable({ items, meta, page, onPageChange, onViewDetail }: AuditTableProps) {
  const columns = useMemo<ColumnDef<AuditLog>[]>(
    () => [
      {
        id: 'waktu',
        header: 'Waktu',
        cell: ({ row }) => (
          <span className="text-sm whitespace-nowrap">
            {formatTanggalWaktu(row.original.created_at) || '—'}
          </span>
        ),
      },
      {
        id: 'aktor',
        header: 'Aktor',
        cell: ({ row }) => (
          <div className="flex max-w-xs flex-col gap-1">
            <span className="text-sm font-medium">{getAuditActorLabel(row.original)}</span>
            {row.original.user_id ? (
              <span className="text-xs break-all text-muted-foreground">
                {row.original.user_id}
              </span>
            ) : null}
          </div>
        ),
      },
      {
        id: 'asrama',
        header: 'Asrama',
        cell: ({ row }) =>
          row.original.asrama_id === null ? (
            <Badge variant="secondary">Global</Badge>
          ) : (
            <span className="text-sm">{getAuditAsramaLabel(row.original)}</span>
          ),
      },
      {
        id: 'aksi',
        header: 'Aksi',
        cell: ({ row }) => (
          <Badge variant="outline" className="font-mono text-[11px]">
            {row.original.aksi}
          </Badge>
        ),
      },
      {
        id: 'entitas',
        header: 'Entitas',
        cell: ({ row }) => (
          <div className="flex max-w-xs flex-col gap-1">
            <span className="text-sm">{row.original.entitas}</span>
            {row.original.entitas_id ? (
              <span className="text-xs break-all text-muted-foreground">
                {row.original.entitas_id}
              </span>
            ) : null}
          </div>
        ),
      },
      {
        id: 'ringkasan',
        header: 'Ringkasan detail',
        cell: ({ row }) => {
          const summary = summarizeAuditDetail(row.original.detail)
          return summary ? (
            <span className="block max-w-xs text-sm text-muted-foreground" title={summary}>
              {summary}
            </span>
          ) : (
            <span className="text-sm text-muted-foreground">—</span>
          )
        },
      },
      {
        id: 'detail',
        header: 'Detail',
        cell: ({ row }) => (
          <Button
            type="button"
            variant="outline"
            size="xs"
            aria-label={`Lihat detail audit ${row.original.aksi} untuk ${row.original.entitas}`}
            onClick={() => onViewDetail(row.original)}
          >
            <Eye aria-hidden="true" />
            Lihat detail
          </Button>
        ),
      },
    ],
    [onViewDetail],
  )

  const perPage = Math.max(1, meta.page_size)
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
          <EmptyTitle>Belum ada audit log</EmptyTitle>
          <EmptyDescription>
            Belum ada catatan audit yang sesuai dengan filter pada asrama aktif ini.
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
          Menampilkan {start}–{end} dari {formatAuditCount(meta.total)} data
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
