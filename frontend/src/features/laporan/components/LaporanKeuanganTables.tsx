import { Badge } from '@/components/ui/badge'
import { TableCell, TableRow } from '@/components/ui/table'
import { formatRupiah, formatTanggal, formatTanggalWaktu } from '@/lib/format'

import type { KeuanganPembayaranRow, KeuanganTagihanRow } from '../api'
import { formatPeriode, labelStatusPembayaran, labelStatusTagihan } from '../utils'
import { LaporanTableSection } from './LaporanTableSection'

const tagihanColumns = [
  'Asrama',
  'Penghuni',
  'Kamar',
  'Periode',
  'Nominal',
  'Jatuh tempo',
  'Status',
]

const pembayaranColumns = [
  'Asrama',
  'Penghuni',
  'Periode',
  'Nominal',
  'Status',
  'Dibuat',
  'Diverifikasi',
  'Catatan verifikasi',
]

function tagihanVariant(status: string) {
  if (status === 'paid') return 'success' as const
  if (status === 'pending_verification') return 'warning' as const
  return 'outline' as const
}

function pembayaranVariant(status: string) {
  if (status === 'verified') return 'success' as const
  if (status === 'pending') return 'warning' as const
  if (status === 'rejected') return 'destructive' as const
  return 'outline' as const
}

type Props = {
  tagihan: KeuanganTagihanRow[]
  pembayaran: KeuanganPembayaranRow[]
}

export function LaporanKeuanganTables({ tagihan, pembayaran }: Props) {
  return (
    <div className="flex flex-col gap-6">
      <LaporanTableSection
        id="laporan-tagihan"
        title="Daftar tagihan"
        description="Tagihan per penghuni pada periode yang dipilih."
        columns={tagihanColumns}
        isEmpty={tagihan.length === 0}
        emptyMessage="Belum ada tagihan pada filter ini."
      >
        {tagihan.map((row) => (
          <TableRow key={row.tagihan_id}>
            <TableCell>{row.asrama_nama || '-'}</TableCell>
            <TableCell className="font-medium whitespace-nowrap">
              {row.nama_penghuni || '-'}
            </TableCell>
            <TableCell className="whitespace-nowrap">{row.kamar_kode || '-'}</TableCell>
            <TableCell className="whitespace-nowrap">{formatPeriode(row.periode)}</TableCell>
            <TableCell className="whitespace-nowrap">{formatRupiah(row.nominal)}</TableCell>
            <TableCell className="whitespace-nowrap">
              {formatTanggal(row.jatuh_tempo) || '-'}
            </TableCell>
            <TableCell>
              <Badge variant={tagihanVariant(row.status)}>{labelStatusTagihan(row.status)}</Badge>
            </TableCell>
          </TableRow>
        ))}
      </LaporanTableSection>

      <LaporanTableSection
        id="laporan-pembayaran"
        title="Daftar pembayaran"
        description="Riwayat pembayaran dan status verifikasinya."
        columns={pembayaranColumns}
        isEmpty={pembayaran.length === 0}
        emptyMessage="Belum ada pembayaran pada filter ini."
      >
        {pembayaran.map((row) => (
          <TableRow key={row.pembayaran_id}>
            <TableCell>{row.asrama_nama || '-'}</TableCell>
            <TableCell className="font-medium whitespace-nowrap">
              {row.nama_penghuni || '-'}
            </TableCell>
            <TableCell className="whitespace-nowrap">{formatPeriode(row.periode)}</TableCell>
            <TableCell className="whitespace-nowrap">{formatRupiah(row.nominal)}</TableCell>
            <TableCell>
              <Badge variant={pembayaranVariant(row.status)}>
                {labelStatusPembayaran(row.status)}
              </Badge>
            </TableCell>
            <TableCell className="whitespace-nowrap">
              {formatTanggalWaktu(row.dibuat_pada) || '-'}
            </TableCell>
            <TableCell className="whitespace-nowrap">
              {row.diverifikasi_pada ? formatTanggalWaktu(row.diverifikasi_pada) : '-'}
            </TableCell>
            <TableCell className="min-w-48 whitespace-pre-line">
              {row.catatan_verifikasi || '-'}
            </TableCell>
          </TableRow>
        ))}
      </LaporanTableSection>
    </div>
  )
}
