import { z } from 'zod'

import type { LaporanJenis } from './api'
import { LAPORAN_JENIS } from './api'

const periodePattern = /^\d{4}-(0[1-9]|1[0-2])$/
const tanggalPattern = /^\d{4}-\d{2}-\d{2}$/

export const laporanJenisSchema = z.enum(LAPORAN_JENIS)

function isValidTanggal(value: string): boolean {
  if (!tanggalPattern.test(value)) return false
  const [year, month, day] = value.split('-').map(Number)
  const parsed = new Date(Date.UTC(year, month - 1, day))
  return (
    parsed.getUTCFullYear() === year &&
    parsed.getUTCMonth() === month - 1 &&
    parsed.getUTCDate() === day
  )
}

export const laporanFilterSchema = z
  .object({
    jenis: laporanJenisSchema,
    periode: z.string().trim(),
    status: z.string().trim(),
    tanggal_dari: z.string().trim(),
    tanggal_sampai: z.string().trim(),
    kondisi: z.string().trim(),
  })
  .superRefine((values, ctx) => {
    const validatePeriode = () => {
      if (values.periode && !periodePattern.test(values.periode)) {
        ctx.addIssue({
          code: 'custom',
          path: ['periode'],
          message: 'Format periode harus YYYY-MM.',
        })
      }
    }

    const validateTanggal = () => {
      if (values.tanggal_dari && !isValidTanggal(values.tanggal_dari)) {
        ctx.addIssue({
          code: 'custom',
          path: ['tanggal_dari'],
          message: 'Format tanggal harus YYYY-MM-DD.',
        })
      }
      if (values.tanggal_sampai && !isValidTanggal(values.tanggal_sampai)) {
        ctx.addIssue({
          code: 'custom',
          path: ['tanggal_sampai'],
          message: 'Format tanggal harus YYYY-MM-DD.',
        })
      }
      if (
        isValidTanggal(values.tanggal_dari) &&
        isValidTanggal(values.tanggal_sampai) &&
        values.tanggal_dari > values.tanggal_sampai
      ) {
        ctx.addIssue({
          code: 'custom',
          path: ['tanggal_sampai'],
          message: 'Tanggal akhir tidak boleh sebelum tanggal awal.',
        })
      }
    }

    switch (values.jenis) {
      case 'penghuni':
        validatePeriode()
        if (values.status && values.status !== 'active' && values.status !== 'moved_out') {
          ctx.addIssue({
            code: 'custom',
            path: ['status'],
            message: 'Status harus active atau moved_out.',
          })
        }
        break
      case 'keuangan':
        validatePeriode()
        break
      case 'inventaris':
        if (
          values.kondisi &&
          values.kondisi !== 'baik' &&
          values.kondisi !== 'rusak_ringan' &&
          values.kondisi !== 'rusak_berat'
        ) {
          ctx.addIssue({
            code: 'custom',
            path: ['kondisi'],
            message: 'Kondisi harus baik, rusak_ringan, atau rusak_berat.',
          })
        }
        break
      case 'absensi':
      case 'tamu':
        validateTanggal()
        break
    }
  })

export type LaporanFilterValues = z.infer<typeof laporanFilterSchema>

export function emptyLaporanFilterValues(jenis: LaporanJenis): LaporanFilterValues {
  return {
    jenis,
    periode: '',
    status: '',
    tanggal_dari: '',
    tanggal_sampai: '',
    kondisi: '',
  }
}
