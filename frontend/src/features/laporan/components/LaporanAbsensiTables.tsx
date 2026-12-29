import { Badge } from '@/components/ui/badge'
import { TableCell, TableRow } from '@/components/ui/table'
import { formatTanggal, formatTanggalWaktu, formatWaktu } from '@/lib/format'

import type { AbsensiHadirRow, AbsensiRekapRow } from '../api'
import { formatAngka, labelStatusAbsensi } from '../utils'
import { LaporanTableSection } from './LaporanTableSection'

const rekapColumns = [
  'Asrama',
  'Kegiatan',
  'Tanggal',
  'Waktu mulai',
  'Hadir',
  'Izin',
  'Sakit',
  'Alpa',
  'Total',
]

const hadirColumns = ['Asrama', 'Kegiatan', 'Tanggal', 'Nama', 'Status', 'Dicatat pada']

function absensiVariant(status: string) {
  if (status === 'hadir') return 'success' as const
  if (status === 'izin' || status === 'sakit') return 'warning' as const
  if (status === 'alpa') return 'destructive' as const
  return 'outline' as const
}

type Props = {
  rekap: AbsensiRekapRow[]
  daftarHadir: AbsensiHadirRow[]
}

export function LaporanAbsensiTables({ rekap, daftarHadir }: Props) {
  return (
    <div className="flex flex-col gap-6">
      <LaporanTableSection
        id="laporan-rekap-absensi"
        title="Rekap per kegiatan"
        description="Jumlah kehadiran per status untuk setiap kegiatan."
        columns={rekapColumns}
        isEmpty={rekap.length === 0}
        emptyMessage="Belum ada kegiatan pada filter ini."
      >
        {rekap.map((row) => (
          <TableRow key={row.kegiatan_id}>
            <TableCell>{row.asrama_nama || '-'}</TableCell>
            <TableCell className="font-medium whitespace-nowrap">
              {row.kegiatan_nama || '-'}
            </TableCell>
            <TableCell className="whitespace-nowrap">{formatTanggal(row.tanggal) || '-'}</TableCell>
            <TableCell className="whitespace-nowrap">
              {formatWaktu(row.waktu_mulai) || '-'}
            </TableCell>
            <TableCell>{formatAngka(row.hadir)}</TableCell>
            <TableCell>{formatAngka(row.izin)}</TableCell>
            <TableCell>{formatAngka(row.sakit)}</TableCell>
            <TableCell>{formatAngka(row.alpa)}</TableCell>
            <TableCell>{formatAngka(row.total)}</TableCell>
          </TableRow>
        ))}
      </LaporanTableSection>

      <LaporanTableSection
        id="laporan-daftar-hadir"
        title="Daftar hadir"
        description="Status absensi setiap peserta per kegiatan."
        columns={hadirColumns}
        isEmpty={daftarHadir.length === 0}
        emptyMessage="Belum ada absensi tercatat pada filter ini."
      >
        {daftarHadir.map((row) => (
          <TableRow key={`${row.kegiatan_id}-${row.user_id}`}>
            <TableCell>{row.asrama_nama || '-'}</TableCell>
            <TableCell className="font-medium whitespace-nowrap">
              {row.kegiatan_nama || '-'}
            </TableCell>
            <TableCell className="whitespace-nowrap">{formatTanggal(row.tanggal) || '-'}</TableCell>
            <TableCell className="whitespace-nowrap">{row.nama || '-'}</TableCell>
            <TableCell>
              <Badge variant={absensiVariant(row.status)}>{labelStatusAbsensi(row.status)}</Badge>
            </TableCell>
            <TableCell className="whitespace-nowrap">
              {formatTanggalWaktu(row.dicatat_at) || '-'}
            </TableCell>
          </TableRow>
        ))}
      </LaporanTableSection>
    </div>
  )
}
