import { z } from 'zod'

import type { Asrama } from './api'

const dokumenLines = (value: string) =>
  value
    .split('\n')
    .map((item) => item.trim())
    .filter(Boolean)

export const asramaFormSchema = z
  .object({
    nama: z
      .string()
      .trim()
      .min(1, 'Nama asrama wajib diisi.')
      .max(120, 'Nama maksimal 120 karakter.'),
    jenis: z.enum(['putra', 'putri'], { error: 'Jenis asrama wajib dipilih.' }),
    alamat: z.string().trim().max(2000, 'Alamat maksimal 2000 karakter.'),
    aturan_keanggotaan: z.string().trim().max(5000, 'Aturan keanggotaan maksimal 5000 karakter.'),
    iuran_nominal: z
      .number({ error: 'Iuran wajib berupa angka.' })
      .int('Iuran harus bilangan bulat.')
      .min(0, 'Iuran tidak boleh negatif.'),
    periode_tagihan: z.enum(['bulanan', 'triwulanan', 'semesteran', 'tahunan'], {
      error: 'Periode tagihan wajib dipilih.',
    }),
    tanggal_jatuh_tempo: z
      .number({ error: 'Tanggal jatuh tempo wajib berupa angka.' })
      .int('Tanggal jatuh tempo harus bilangan bulat.')
      .min(1, 'Tanggal jatuh tempo minimal 1.')
      .max(28, 'Tanggal jatuh tempo maksimal 28.'),
    syarat_asal_daerah: z.string().trim().max(100, 'Syarat asal daerah maksimal 100 karakter.'),
    wajib_status_pelajar: z.boolean(),
    dokumen_wajib_text: z.string(),
    pendaftaran_dibuka: z.boolean(),
    is_active: z.boolean(),
  })
  .superRefine((values, ctx) => {
    const lines = dokumenLines(values.dokumen_wajib_text)
    if (lines.length > 10) {
      ctx.addIssue({
        code: 'custom',
        path: ['dokumen_wajib_text'],
        message: 'Maksimal 10 dokumen wajib.',
      })
    }
    if (lines.some((line) => line.length > 30)) {
      ctx.addIssue({
        code: 'custom',
        path: ['dokumen_wajib_text'],
        message: 'Setiap dokumen wajib maksimal 30 karakter.',
      })
    }
  })

export type AsramaFormValues = z.infer<typeof asramaFormSchema>

export const defaultAsramaValues: AsramaFormValues = {
  nama: '',
  jenis: 'putra',
  alamat: '',
  aturan_keanggotaan: '',
  iuran_nominal: 0,
  periode_tagihan: 'bulanan',
  tanggal_jatuh_tempo: 1,
  syarat_asal_daerah: '',
  wajib_status_pelajar: true,
  dokumen_wajib_text: '',
  pendaftaran_dibuka: true,
  is_active: true,
}

export function asramaToFormValues(item: Asrama): AsramaFormValues {
  return {
    nama: item.nama,
    jenis: item.jenis,
    alamat: item.alamat,
    aturan_keanggotaan: item.aturan_keanggotaan,
    iuran_nominal: item.iuran_nominal,
    periode_tagihan: item.periode_tagihan,
    tanggal_jatuh_tempo: item.tanggal_jatuh_tempo,
    syarat_asal_daerah: item.syarat_asal_daerah ?? '',
    wajib_status_pelajar: item.wajib_status_pelajar,
    dokumen_wajib_text: item.dokumen_wajib.join('\n'),
    pendaftaran_dibuka: item.pendaftaran_dibuka,
    is_active: item.is_active,
  }
}

export function parseDokumenWajib(value: string): string[] {
  return dokumenLines(value)
}
