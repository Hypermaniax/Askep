import { flexRender } from '@tanstack/react-table'
import {
  getCoreRowModel,
  getFilteredRowModel,
  getPaginationRowModel,
  useLegacyTable as useReactTable,
  type LegacyColumnDef as ColumnDef,
} from '@tanstack/react-table/legacy'
import { ChevronLeft, ChevronRight, Search } from 'lucide-react'
import { useCallback, useMemo } from 'react'
import { useSearchParams } from 'react-router-dom'

import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'

export type DataTableColumn<TData extends Record<string, unknown>> = ColumnDef<TData>

type DataTableProps<TData extends Record<string, unknown>> = {
  data: TData[]
  columns: ColumnDef<TData>[]
  getRowId: (row: TData) => string
  filterText: (row: TData) => string
  searchPlaceholder: string
  searchLabel?: string
  emptyTitle: string
  emptyDescription?: string
  pageSize?: number
}

export function DataTable<TData extends Record<string, unknown>>({
  data,
  columns,
  getRowId,
  filterText,
  searchPlaceholder,
  searchLabel = 'Cari data',
  emptyTitle,
  emptyDescription,
  pageSize = 10,
}: DataTableProps<TData>) {
  const [searchParams, setSearchParams] = useSearchParams()
  const query = searchParams.get('q') ?? ''
  const pageParam = Number(searchParams.get('page') ?? '1')
  const pageIndex = Number.isFinite(pageParam) && pageParam > 0 ? pageParam - 1 : 0

  const updateParams = useCallback(
    (changes: Record<string, string | null>) => {
      setSearchParams(
        (previous) => {
          const next = new URLSearchParams(previous)
          for (const [key, value] of Object.entries(changes)) {
            if (value === null || value === '') next.delete(key)
            else next.set(key, value)
          }
          return next
        },
        { replace: true },
      )
    },
    [setSearchParams],
  )

  const pagination = useMemo(() => ({ pageIndex, pageSize }), [pageIndex, pageSize])

  const globalFilterFn = useCallback(
    (row: { original: TData }, _columnId: string, filterValue: unknown) => {
      const needle = String(filterValue ?? '')
        .trim()
        .toLowerCase()
      if (!needle) return true
      return filterText(row.original).toLowerCase().includes(needle)
    },
    [filterText],
  )

  const table = useReactTable({
    data,
    columns,
    getRowId,
    state: { globalFilter: query, pagination },
    onGlobalFilterChange: (updater) => {
      const next = typeof updater === 'function' ? updater(query) : updater
      updateParams({ q: String(next ?? ''), page: null })
    },
    onPaginationChange: (updater) => {
      const next = typeof updater === 'function' ? updater(pagination) : updater
      updateParams({ page: next.pageIndex === 0 ? null : String(next.pageIndex + 1) })
    },
    globalFilterFn,
    getCoreRowModel: getCoreRowModel(),
    getFilteredRowModel: getFilteredRowModel(),
    getPaginationRowModel: getPaginationRowModel(),
    autoResetPageIndex: true,
  })

  const rows = table.getRowModel().rows
  const rowCount = table.getFilteredRowModel().rows.length
  const pageCount = table.getPageCount()
  const start = rowCount === 0 ? 0 : pagination.pageIndex * pagination.pageSize + 1
  const end = Math.min(rowCount, (pagination.pageIndex + 1) * pagination.pageSize)

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-col gap-2 sm:max-w-sm">
        <Label htmlFor="table-search" className="sr-only">
          {searchLabel}
        </Label>
        <div className="relative">
          <Search
            aria-hidden="true"
            className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            id="table-search"
            type="search"
            value={query}
            onChange={(event) => table.setGlobalFilter(event.target.value)}
            placeholder={searchPlaceholder}
            className="pl-9"
          />
        </div>
      </div>

      {rows.length === 0 ? (
        <Empty>
          <EmptyHeader>
            <EmptyTitle>{query ? 'Data tidak ditemukan' : emptyTitle}</EmptyTitle>
            <EmptyDescription>
              {query
                ? `Tidak ada data yang cocok dengan “${query}”.`
                : (emptyDescription ?? 'Belum ada data untuk ditampilkan.')}
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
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
              {rows.map((row) => (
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
      )}

      {rowCount > 0 ? (
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p className="text-xs text-muted-foreground">
            Menampilkan {start}–{end} dari {rowCount} data
          </p>
          <div className="flex items-center gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => table.previousPage()}
              disabled={!table.getCanPreviousPage()}
            >
              <ChevronLeft aria-hidden="true" />
              Sebelumnya
            </Button>
            <span className="text-xs font-semibold">
              {pageCount === 0 ? 0 : pagination.pageIndex + 1} / {pageCount || 1}
            </span>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => table.nextPage()}
              disabled={!table.getCanNextPage()}
            >
              Berikutnya
              <ChevronRight aria-hidden="true" />
            </Button>
          </div>
        </div>
      ) : null}
    </div>
  )
}
