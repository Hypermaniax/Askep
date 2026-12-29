import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { formatTanggalWaktu } from '@/lib/format'

import type { LaporanReport } from '../api'
import { buildLaporanSummary, hasLaporanRows } from '../utils'
import { LaporanAbsensiTables } from './LaporanAbsensiTables'
import { LaporanInventarisTable } from './LaporanInventarisTable'
import { LaporanKeuanganTables } from './LaporanKeuanganTables'
import { LaporanPenghuniTable } from './LaporanPenghuniTable'
import { LaporanSummaryCards } from './LaporanSummaryCards'
import { LaporanTamuTable } from './LaporanTamuTable'

function LaporanTables({ report }: { report: LaporanReport }) {
  switch (report.jenis) {
    case 'penghuni':
      return <LaporanPenghuniTable rows={report.daftar} />
    case 'keuangan':
      return (
        <LaporanKeuanganTables
          tagihan={report.daftar_tagihan}
          pembayaran={report.daftar_pembayaran}
        />
      )
    case 'inventaris':
      return <LaporanInventarisTable rows={report.daftar} />
    case 'absensi':
      return <LaporanAbsensiTables rekap={report.rekap} daftarHadir={report.daftar_hadir} />
    case 'tamu':
      return <LaporanTamuTable rows={report.daftar} />
  }
}

export function LaporanPreview({ report }: { report: LaporanReport }) {
  const summary = buildLaporanSummary(report)
  const hasRows = hasLaporanRows(report)

  return (
    <div className="flex flex-col gap-6">
      <p className="text-xs text-muted-foreground">
        Dibuat pada {formatTanggalWaktu(report.dibuat_pada) || '-'}
      </p>
      <LaporanSummaryCards items={summary} />
      {hasRows ? (
        <LaporanTables report={report} />
      ) : (
        <Empty>
          <EmptyHeader>
            <EmptyTitle>Belum ada data laporan</EmptyTitle>
            <EmptyDescription>
              Tidak ada data yang cocok dengan jenis dan filter laporan ini. Ubah atau reset filter
              untuk melihat data lain.
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      )}
    </div>
  )
}
