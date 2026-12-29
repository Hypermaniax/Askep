import { describe, expect, it } from 'vitest'

import { berandaKeys } from './query-keys'

describe('berandaKeys', () => {
  it('semua key publik diawali public dan tanpa asramaId', () => {
    expect(berandaKeys.all()).toEqual(['public'])
    expect(berandaKeys.beritaList({ page: 1, per_page: 3 })[0]).toBe('public')
    expect(berandaKeys.beritaTerbaru(3)).toEqual(['public', 'berita', 'terbaru', 3])
    expect(berandaKeys.beritaDetail('slug-saya')).toEqual([
      'public',
      'berita',
      'detail',
      'slug-saya',
    ])
    expect(berandaKeys.kegiatanList({ page: 2, per_page: 6 })[0]).toBe('public')
    expect(berandaKeys.kegiatanMendatang(3)).toEqual(['public', 'kegiatan', 'mendatang', 3])
    expect(berandaKeys.filterOptions()).toEqual(['public', 'berita', 'opsi-filter'])
  })

  it('menormalkan parameter filter kosong dan urutan key', () => {
    expect(
      berandaKeys.beritaList({ asrama_id: 'abc', page: 1, per_page: 9, kategori: '' }),
    ).toEqual(['public', 'berita', 'list', { asrama_id: 'abc', page: 1, per_page: 9 }])
  })
})
