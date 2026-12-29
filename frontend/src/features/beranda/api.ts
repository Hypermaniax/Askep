import { apiClient } from '@/lib/api-client'

export type BeritaListParams = {
  page?: number
  per_page?: number
  kategori?: string
  asrama_id?: string
}

export type KegiatanListParams = {
  page?: number
  per_page?: number
}

export type BeritaPublik = {
  id: string
  judul: string
  slug: string
  ringkasan: string | null
  isi: string
  kategori: string | null
  asrama_nama: string
  asrama_jenis: string
  published_at: string | null
  cover_url: string | null
}

export type KegiatanPublik = {
  id: string
  asrama_nama: string
  nama: string
  deskripsi: string
  tanggal: string
  waktu_mulai: string
  waktu_selesai: string | null
  lokasi: string | null
  cover_url: string | null
}

export type ListMeta = {
  page: number
  per_page: number
  total: number
}

export type BeritaPublikList = {
  items: BeritaPublik[]
  meta: ListMeta
}

export type KegiatanPublikList = {
  items: KegiatanPublik[]
  meta: ListMeta
}

export type AsramaOption = {
  id: string
  nama: string
  jenis: string
}

export type BeritaFilterOptions = {
  kategori: string[]
  asrama: AsramaOption[]
}

function buildQuery(params: Record<string, string | number | undefined>): string {
  const query = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value === undefined) {
      continue
    }
    const trimmed = typeof value === 'string' ? value.trim() : value
    if (trimmed === '') {
      continue
    }
    query.set(key, String(trimmed))
  }
  const serialized = query.toString()
  return serialized ? `?${serialized}` : ''
}

export async function listBeritaPublik(params: BeritaListParams = {}): Promise<BeritaPublikList> {
  const query = buildQuery({
    page: params.page,
    per_page: params.per_page,
    kategori: params.kategori,
    asrama_id: params.asrama_id,
  })
  const response = await apiClient.get<{ data: BeritaPublikList }>(`/public/berita${query}`)
  return response.data
}

export async function getBeritaPublikBySlug(slug: string): Promise<BeritaPublik> {
  const response = await apiClient.get<{ data: BeritaPublik }>(
    `/public/berita/${encodeURIComponent(slug)}`,
  )
  return response.data
}

export async function listKegiatanPublik(
  params: KegiatanListParams = {},
): Promise<KegiatanPublikList> {
  const query = buildQuery({ page: params.page, per_page: params.per_page })
  const response = await apiClient.get<{ data: KegiatanPublikList }>(`/public/kegiatan${query}`)
  return response.data
}

export async function getBeritaFilterOptions(): Promise<BeritaFilterOptions> {
  const response = await apiClient.get<{ data: BeritaFilterOptions }>('/public/berita/opsi-filter')
  return response.data
}
