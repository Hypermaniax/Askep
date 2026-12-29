import { TableCell, TableRow } from '@/components/ui/table'
import { formatTanggalWaktu } from '@/lib/format'

import type { TamuRow } from '../api'
import { LaporanTableSection } from './LaporanTableSection'

const columns = [
  'Asrama',
  'Nama',
  'No HP',
  'Asal',
  'Tujuan',
  'Warga dituju',
  'Waktu masuk',
  'Waktu keluar',
  'Catatan',
]

export function LaporanTamuTable({ rows }: { rows: TamuRow[] }) {
  return (
    <LaporanTableSection
      id="laporan-tamu"
      title="Daftar tamu"
      description="Kunjungan tamu pada rentang tanggal yang dipilih."
      columns={columns}
      isEmpty={rows.length === 0}
      emptyMessage="Belum ada tamu pada filter ini."
    >
      {rows.map((row) => (
        <TableRow key={row.id}>
          <TableCell>{row.asrama_nama || '-'}</TableCell>
          <TableCell className="font-medium whitespace-nowrap">{row.nama || '-'}</TableCell>
          <TableCell className="whitespace-nowrap">{row.no_hp || '-'}</TableCell>
          <TableCell>{row.asal || '-'}</TableCell>
          <TableCell className="min-w-44 whitespace-pre-line">{row.tujuan || '-'}</TableCell>
          <TableCell className="whitespace-nowrap">{row.warga_dituju || '-'}</TableCell>
          <TableCell className="whitespace-nowrap">
            {formatTanggalWaktu(row.waktu_masuk) || '-'}
          </TableCell>
          <TableCell className="whitespace-nowrap">
            {row.waktu_keluar ? formatTanggalWaktu(row.waktu_keluar) : 'Belum keluar'}
          </TableCell>
          <TableCell className="min-w-48 whitespace-pre-line">{row.catatan || '-'}</TableCell>
        </TableRow>
      ))}
    </LaporanTableSection>
  )
}
