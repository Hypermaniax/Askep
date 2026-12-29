import { Badge } from '@/components/ui/badge'
import { TableCell, TableRow } from '@/components/ui/table'
import { formatTanggalWaktu } from '@/lib/format'

import type { PenghuniRow } from '../api'
import { labelJenisKelamin, labelStatusPelajar, labelStatusPenghuni } from '../utils'
import { LaporanTableSection } from './LaporanTableSection'

const columns = [
  'Asrama',
  'Nama',
  'Email',
  'No HP',
  'Asal daerah',
  'Jenis kelamin',
  'Status pelajar',
  'Kamar',
  'Status',
  'Masuk',
  'Keluar',
]

function statusVariant(status: string) {
  if (status === 'active') return 'success' as const
  if (status === 'moved_out') return 'neutral' as const
  return 'outline' as const
}

export function LaporanPenghuniTable({ rows }: { rows: PenghuniRow[] }) {
  return (
    <LaporanTableSection
      id="laporan-penghuni"
      title="Daftar penghuni"
      columns={columns}
      isEmpty={rows.length === 0}
      emptyMessage="Belum ada penghuni pada filter ini."
    >
      {rows.map((row) => (
        <TableRow key={`${row.user_id}-${row.asrama_id}-${row.check_in_at}`}>
          <TableCell>{row.asrama_nama || '-'}</TableCell>
          <TableCell className="font-medium whitespace-nowrap">{row.nama || '-'}</TableCell>
          <TableCell>{row.email || '-'}</TableCell>
          <TableCell className="whitespace-nowrap">{row.no_hp || '-'}</TableCell>
          <TableCell>{row.asal_daerah || '-'}</TableCell>
          <TableCell>{labelJenisKelamin(row.jenis_kelamin) || '-'}</TableCell>
          <TableCell>{labelStatusPelajar(row.status_pelajar) || '-'}</TableCell>
          <TableCell className="whitespace-nowrap">{row.kamar_kode || '-'}</TableCell>
          <TableCell>
            <Badge variant={statusVariant(row.status)}>{labelStatusPenghuni(row.status)}</Badge>
          </TableCell>
          <TableCell className="whitespace-nowrap">
            {formatTanggalWaktu(row.check_in_at) || '-'}
          </TableCell>
          <TableCell className="whitespace-nowrap">
            {row.check_out_at ? formatTanggalWaktu(row.check_out_at) : '-'}
          </TableCell>
        </TableRow>
      ))}
    </LaporanTableSection>
  )
}
