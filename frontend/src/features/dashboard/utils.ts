import type { DashboardRingkasan } from './api'

export type DashboardMetric = {
  key: string
  label: string
  value: string
  detail?: string
}

export function buildDashboardMetrics(
  ringkasan: DashboardRingkasan | null | undefined,
): DashboardMetric[] {
  if (!ringkasan) return []
  const metrics: DashboardMetric[] = []

  if (ringkasan.pendaftaran_pending !== undefined) {
    metrics.push({
      key: 'pendaftaran_pending',
      label: 'Pendaftaran menunggu',
      value: String(ringkasan.pendaftaran_pending),
      detail: 'Calon warga yang perlu ditinjau.',
    })
  }
  if (ringkasan.penghuni_aktif !== undefined) {
    metrics.push({
      key: 'penghuni_aktif',
      label: 'Penghuni aktif',
      value: String(ringkasan.penghuni_aktif),
      detail: 'Warga berstatus penghuni aktif.',
    })
  }
  if (ringkasan.kamar_terpakai !== undefined || ringkasan.kapasitas_kamar !== undefined) {
    const terpakai = ringkasan.kamar_terpakai
    const kapasitas = ringkasan.kapasitas_kamar
    const value =
      terpakai !== undefined && kapasitas !== undefined
        ? `${terpakai}/${kapasitas}`
        : String(terpakai ?? kapasitas ?? 0)
    const detailParts: string[] = []
    if (ringkasan.kamar_aktif !== undefined)
      detailParts.push(`${ringkasan.kamar_aktif} kamar aktif`)
    if (ringkasan.penghuni_berkamar !== undefined) {
      detailParts.push(`${ringkasan.penghuni_berkamar} penghuni berkamar`)
    }
    metrics.push({
      key: 'kamar',
      label: 'Kamar terpakai',
      value,
      detail: detailParts.length > 0 ? `${detailParts.join(' · ')}.` : undefined,
    })
  }
  if (ringkasan.tagihan_belum_lunas !== undefined) {
    metrics.push({
      key: 'tagihan_belum_lunas',
      label: 'Tagihan belum lunas',
      value: String(ringkasan.tagihan_belum_lunas),
      detail:
        ringkasan.cakupan_tagihan === 'pribadi'
          ? 'Tagihan pribadi Anda.'
          : ringkasan.cakupan_tagihan === 'asrama'
            ? 'Seluruh asrama.'
            : undefined,
    })
  }
  if (ringkasan.pembayaran_pending !== undefined) {
    metrics.push({
      key: 'pembayaran_pending',
      label: 'Pembayaran menunggu verifikasi',
      value: String(ringkasan.pembayaran_pending),
      detail: 'Bukti bayar yang perlu diperiksa.',
    })
  }
  if (ringkasan.inventaris_rusak !== undefined) {
    metrics.push({
      key: 'inventaris_rusak',
      label: 'Inventaris rusak',
      value: String(ringkasan.inventaris_rusak),
      detail: 'Rusak ringan dan rusak berat.',
    })
  }
  if (ringkasan.kegiatan_terdekat !== undefined) {
    metrics.push({
      key: 'kegiatan_terdekat',
      label: 'Kegiatan terdekat',
      value: String(ringkasan.kegiatan_terdekat),
      detail: 'Kegiatan mulai hari ini atau mendatang.',
    })
  }
  return metrics
}
