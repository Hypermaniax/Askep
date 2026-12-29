import type { BeritaListParams, KegiatanListParams } from './api'

function normalized(key: Record<string, string | number | undefined>) {
  return Object.fromEntries(
    Object.entries(key)
      .filter(([, value]) => value !== undefined && value !== '')
      .sort(([left], [right]) => left.localeCompare(right)),
  )
}

export const berandaKeys = {
  all: () => ['public'] as const,
  beritaList: (params: BeritaListParams) =>
    ['public', 'berita', 'list', normalized(params)] as const,
  beritaTerbaru: (limit: number) => ['public', 'berita', 'terbaru', limit] as const,
  beritaDetail: (slug: string) => ['public', 'berita', 'detail', slug] as const,
  kegiatanList: (params: KegiatanListParams) =>
    ['public', 'kegiatan', 'list', normalized(params)] as const,
  kegiatanMendatang: (limit: number) => ['public', 'kegiatan', 'mendatang', limit] as const,
  filterOptions: () => ['public', 'berita', 'opsi-filter'] as const,
}
