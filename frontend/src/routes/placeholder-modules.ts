export type PlaceholderModule = {
  path: string
  menuKode: string
  title: string
}

export const placeholderModules: PlaceholderModule[] = [
  { path: 'guest-book', menuKode: 'buku_tamu', title: 'Buku Tamu' },
  { path: 'organization', menuKode: 'struktur_organisasi', title: 'Struktur Organisasi' },
  { path: 'announcements', menuKode: 'pengumuman', title: 'Pengumuman' },
  { path: 'manage/news', menuKode: 'berita', title: 'Kelola Berita' },
  { path: 'activity-attendance', menuKode: 'absensi_kegiatan', title: 'Absensi Kegiatan' },
  { path: 'complaints', menuKode: 'pengaduan', title: 'Pengaduan & Kerusakan' },
  { path: 'violations', menuKode: 'pelanggaran', title: 'Pelanggaran' },
  { path: 'area-bookings', menuKode: 'peminjaman_area', title: 'Peminjaman Area' },
  { path: 'reports', menuKode: 'laporan', title: 'Laporan' },
  { path: 'audit', menuKode: 'audit', title: 'Audit' },
  { path: 'settings/users', menuKode: 'pengaturan.pengguna', title: 'Manajemen Pengguna' },
]
