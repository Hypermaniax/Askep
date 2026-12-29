import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import { DashboardMetricGrid } from './components/DashboardMetricGrid'
import { buildDashboardMetrics } from './utils'

afterEach(cleanup)

function byKey(ringkasan: Parameters<typeof buildDashboardMetrics>[0]) {
  return Object.fromEntries(buildDashboardMetrics(ringkasan).map((metric) => [metric.key, metric]))
}

describe('buildDashboardMetrics', () => {
  it('hanya menyertakan angka yang dikirim server', () => {
    expect(buildDashboardMetrics(undefined)).toEqual([])
    expect(buildDashboardMetrics({})).toEqual([])
    expect(buildDashboardMetrics({ penghuni_aktif: 12 })).toEqual([
      {
        key: 'penghuni_aktif',
        label: 'Penghuni aktif',
        value: '12',
        detail: 'Warga berstatus penghuni aktif.',
      },
    ])
  })

  it('memformat kamar, cakupan tagihan, dan seluruh widget', () => {
    const metrics = byKey({
      pendaftaran_pending: 2,
      penghuni_aktif: 12,
      kamar_aktif: 6,
      kamar_terpakai: 4,
      kapasitas_kamar: 16,
      penghuni_berkamar: 10,
      tagihan_belum_lunas: 3,
      cakupan_tagihan: 'pribadi',
      pembayaran_pending: 1,
      inventaris_rusak: 5,
      kegiatan_terdekat: 4,
    })
    expect(Object.keys(metrics)).toEqual([
      'pendaftaran_pending',
      'penghuni_aktif',
      'kamar',
      'tagihan_belum_lunas',
      'pembayaran_pending',
      'inventaris_rusak',
      'kegiatan_terdekat',
    ])
    expect(metrics.kamar).toMatchObject({
      label: 'Kamar terpakai',
      value: '4/16',
      detail: '6 kamar aktif · 10 penghuni berkamar.',
    })
    expect(metrics.tagihan_belum_lunas?.detail).toBe('Tagihan pribadi Anda.')
    expect(metrics.pembayaran_pending?.value).toBe('1')
    expect(metrics.inventaris_rusak?.value).toBe('5')
    expect(metrics.kegiatan_terdekat?.value).toBe('4')
    expect(
      byKey({ tagihan_belum_lunas: 3, cakupan_tagihan: 'asrama' }).tagihan_belum_lunas?.detail,
    ).toBe('Seluruh asrama.')
    expect(byKey({ kamar_terpakai: 4 }).kamar?.value).toBe('4')
  })
})

describe('DashboardMetricGrid', () => {
  it('merender kartu yang tersedia dan menyembunyikan widget tanpa izin', () => {
    render(<DashboardMetricGrid ringkasan={{ penghuni_aktif: 12, inventaris_rusak: 2 }} />)
    expect(screen.getByText('Penghuni aktif')).toBeInTheDocument()
    expect(screen.getByText('12')).toBeInTheDocument()
    expect(screen.getByText('Inventaris rusak')).toBeInTheDocument()
    expect(screen.queryByText('Pembayaran menunggu verifikasi')).not.toBeInTheDocument()
    expect(screen.queryByText('Pendaftaran menunggu')).not.toBeInTheDocument()
    cleanup()

    render(<DashboardMetricGrid ringkasan={{}} />)
    expect(screen.getByText('Belum ada ringkasan')).toBeInTheDocument()
  })
})
