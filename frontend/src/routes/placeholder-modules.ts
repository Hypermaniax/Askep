export type PlaceholderModule = {
  path: string
  menuKode: string
  title: string
}

export const placeholderModules: PlaceholderModule[] = [
  { path: 'organization', menuKode: 'struktur_organisasi', title: 'Struktur Organisasi' },
  { path: 'manage/news', menuKode: 'berita', title: 'Kelola Berita' },
  { path: 'area-bookings', menuKode: 'peminjaman_area', title: 'Peminjaman Area' },
]
