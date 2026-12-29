import { describe, expect, it } from 'vitest'

import { formatPublishedAt, formatRupiah, formatTanggal, formatWaktu } from './format'

describe('format', () => {
  it('memformat tanggal YYYY-MM-DD dengan locale id-ID tanpa pergeseran zona waktu', () => {
    expect(formatTanggal('2026-12-29')).toBe('29 Des 2026')
    expect(formatTanggal('2026-01-01')).toBe('1 Jan 2026')
  })

  it('memformat published_at ISO dalam zona waktu Asia/Jakarta', () => {
    expect(formatPublishedAt('2026-12-29T01:00:00Z')).toBe('29 Des 2026')
    expect(formatPublishedAt('bukan-tanggal')).toBe('')
    expect(formatPublishedAt(null)).toBe('')
  })

  it('memformat rentang waktu kegiatan', () => {
    expect(formatWaktu('09:00')).toBe('09:00 WIB')
    expect(formatWaktu('09:00', '11:30')).toBe('09:00–11:30 WIB')
    expect(formatWaktu('')).toBe('')
  })
})
describe('formatRupiah', () => {
  it('memformat nominal tanpa spasi setelah Rp', () => {
    expect(formatRupiah(1250000)).toBe('Rp1.250.000')
    expect(formatRupiah(0)).toBe('Rp0')
    expect(formatRupiah(null)).toBe('')
  })
})
