import { describe, expect, it } from 'vitest'

import { asramaFormSchema, defaultAsramaValues, parseDokumenWajib } from './schemas'

describe('schema asrama', () => {
  it('menerima konfigurasi valid dan memecah dokumen per baris', () => {
    const result = asramaFormSchema.safeParse({
      ...defaultAsramaValues,
      nama: 'Asrama Putra',
      iuran_nominal: 250000,
      tanggal_jatuh_tempo: 10,
      dokumen_wajib_text: 'KTP\n Kartu Pelajar \n',
    })

    expect(result.success).toBe(true)
    expect(parseDokumenWajib(result.success ? result.data.dokumen_wajib_text : '')).toEqual([
      'KTP',
      'Kartu Pelajar',
    ])
  })

  it('menolak nama kosong, iuran negatif, dan dokumen berlebih', () => {
    const result = asramaFormSchema.safeParse({
      ...defaultAsramaValues,
      nama: '',
      iuran_nominal: -1,
      tanggal_jatuh_tempo: 29,
      dokumen_wajib_text: Array.from({ length: 11 }, (_, index) => `Dokumen ${index + 1}`).join(
        '\n',
      ),
    })

    expect(result.success).toBe(false)
    if (!result.success) {
      const fields = result.error.issues.map((issue) => issue.path.join('.'))
      expect(fields).toContain('nama')
      expect(fields).toContain('iuran_nominal')
      expect(fields).toContain('tanggal_jatuh_tempo')
      expect(fields).toContain('dokumen_wajib_text')
    }
  })
})
