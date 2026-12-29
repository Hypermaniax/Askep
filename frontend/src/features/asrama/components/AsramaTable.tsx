import { Pencil, Trash2 } from 'lucide-react'
import { useMemo } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { DataTable, type DataTableColumn } from '@/components/ui/data-table'
import { formatRupiah } from '@/lib/format'

import type { Asrama } from '../api'
import { labelJenisAsrama, labelPeriodeTagihan } from '../constants'

type AsramaTableProps = {
  items: Asrama[]
  canManage: boolean
  onEdit: (item: Asrama) => void
  onDelete: (item: Asrama) => void
}

export function AsramaTable({ items, canManage, onEdit, onDelete }: AsramaTableProps) {
  const columns = useMemo<DataTableColumn<Asrama>[]>(() => {
    const base: DataTableColumn<Asrama>[] = [
      {
        accessorKey: 'nama',
        header: 'Asrama',
        cell: ({ row }) => (
          <div className="flex max-w-xs flex-col gap-1">
            <span className="font-semibold">{row.original.nama}</span>
            <span className="truncate text-xs text-muted-foreground">
              {row.original.alamat || 'Alamat belum diisi'}
            </span>
          </div>
        ),
      },
      {
        id: 'jenis',
        header: 'Jenis',
        cell: ({ row }) => <Badge variant="outline">{labelJenisAsrama(row.original.jenis)}</Badge>,
      },
      {
        id: 'iuran',
        header: 'Iuran',
        cell: ({ row }) => (
          <div className="flex flex-col gap-1">
            <span className="font-semibold">{formatRupiah(row.original.iuran_nominal)}</span>
            <span className="text-xs text-muted-foreground">
              {labelPeriodeTagihan(row.original.periode_tagihan)} · jatuh tempo tgl{' '}
              {row.original.tanggal_jatuh_tempo}
            </span>
          </div>
        ),
      },
      {
        id: 'status',
        header: 'Status',
        cell: ({ row }) => (
          <div className="flex flex-col items-start gap-1.5">
            <Badge variant={row.original.pendaftaran_dibuka ? 'success' : 'neutral'}>
              {row.original.pendaftaran_dibuka ? 'Pendaftaran dibuka' : 'Pendaftaran ditutup'}
            </Badge>
            <Badge variant={row.original.is_active ? 'outline' : 'destructive'}>
              {row.original.is_active ? 'Aktif' : 'Nonaktif'}
            </Badge>
          </div>
        ),
      },
    ]

    if (canManage) {
      base.push({
        id: 'aksi',
        header: 'Aksi',
        cell: ({ row }) => (
          <div className="flex items-center gap-2">
            <Button
              type="button"
              variant="outline"
              size="xs"
              onClick={() => onEdit(row.original)}
              aria-label={`Ubah ${row.original.nama}`}
            >
              <Pencil aria-hidden="true" />
              Ubah
            </Button>
            <Button
              type="button"
              variant="destructive"
              size="xs"
              onClick={() => onDelete(row.original)}
              aria-label={`Hapus ${row.original.nama}`}
            >
              <Trash2 aria-hidden="true" />
              Hapus
            </Button>
          </div>
        ),
      })
    }

    return base
  }, [canManage, onDelete, onEdit])

  return (
    <DataTable
      data={items}
      columns={columns}
      getRowId={(item) => item.id}
      filterText={(item) =>
        [item.nama, item.alamat, item.jenis, labelPeriodeTagihan(item.periode_tagihan)].join(' ')
      }
      searchLabel="Cari asrama"
      searchPlaceholder="Cari nama, alamat, atau jenis asrama…"
      emptyTitle="Belum ada asrama"
      emptyDescription="Tambahkan asrama untuk mulai mengatur pendaftaran, keuangan, dan role."
    />
  )
}
