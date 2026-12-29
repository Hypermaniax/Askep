import { Badge } from '@/components/ui/badge'
import { TableCell, TableRow } from '@/components/ui/table'

import type { InventarisRow } from '../api'
import { formatAngka, labelKondisi } from '../utils'
import { LaporanTableSection } from './LaporanTableSection'

const columns = ['Asrama', 'Lokasi', 'Nama barang', 'Kategori', 'Jumlah', 'Kondisi', 'Catatan']

function kondisiVariant(kondisi: string) {
  if (kondisi === 'baik') return 'success' as const
  if (kondisi === 'rusak_ringan') return 'warning' as const
  if (kondisi === 'rusak_berat') return 'destructive' as const
  return 'outline' as const
}

export function LaporanInventarisTable({ rows }: { rows: InventarisRow[] }) {
  return (
    <LaporanTableSection
      id="laporan-inventaris"
      title="Daftar inventaris"
      description="Barang inventaris per kamar atau fasilitas umum."
      columns={columns}
      isEmpty={rows.length === 0}
      emptyMessage="Belum ada inventaris pada filter ini."
    >
      {rows.map((row) => (
        <TableRow key={row.id}>
          <TableCell>{row.asrama_nama || '-'}</TableCell>
          <TableCell className="whitespace-nowrap">{row.lokasi || '-'}</TableCell>
          <TableCell className="font-medium whitespace-nowrap">{row.nama || '-'}</TableCell>
          <TableCell>{row.kategori || '-'}</TableCell>
          <TableCell className="whitespace-nowrap">{formatAngka(row.jumlah)}</TableCell>
          <TableCell>
            <Badge variant={kondisiVariant(row.kondisi)}>{labelKondisi(row.kondisi)}</Badge>
          </TableCell>
          <TableCell className="min-w-48 whitespace-pre-line">{row.catatan || '-'}</TableCell>
        </TableRow>
      ))}
    </LaporanTableSection>
  )
}
