export type WhyAsramaIcon = 'newspaper' | 'clipboard' | 'calendar' | 'shield'

export const whyAsramaItems: {
  number: string
  title: string
  description: string
  icon: WhyAsramaIcon
  points?: { label: string; text: string }[]
}[] = [
  {
    number: '01',
    title: 'Informasi asrama terbuka',
    description:
      'Berita terbaru dan agenda kegiatan yang telah terbit dapat dibaca langsung tanpa perlu masuk ke akun.',
    icon: 'newspaper',
    points: [
      { label: 'Berita terbaru', text: 'Kabar dan pengumuman asrama selalu diperbarui.' },
      { label: 'Agenda terbuka', text: 'Jadwal kegiatan tampil lengkap dan mudah dicek.' },
      { label: 'Tanpa login', text: 'Informasi publik bisa dibaca siapa saja.' },
    ],
  },
  {
    number: '02',
    title: 'Pendaftaran lebih terarah',
    description:
      'Calon warga membuat akun untuk mengikuti alur pendaftaran asrama, tanpa menebak langkah yang harus disiapkan.',
    icon: 'clipboard',
  },
  {
    number: '03',
    title: 'Kegiatan mudah dipantau',
    description:
      'Agenda asrama yang dibuka untuk publik tampil lengkap dengan tanggal, waktu, dan lokasi kegiatannya.',
    icon: 'calendar',
  },
  {
    number: '04',
    title: 'Data tiap asrama terjaga',
    description:
      'Asrama Putra dan Asrama Putri dikelola terpisah dengan hak akses masing-masing, sehingga informasi tetap rapi.',
    icon: 'shield',
  },
]

export const asramaProfile = {
  ketua: {
    inisial: 'KA',
    jabatan: 'Ketua Asrama',
    organisasi: 'Pengurus Asrama Kepulauan Riau',
    deskripsi:
      'Mengarahkan kegiatan penghuni, menjaga ketertiban, dan memastikan informasi asrama sampai kepada calon warga maupun penghuni.',
  },
  visi: 'Menjadi lingkungan asrama yang aman, tertib, dan suportif untuk belajar, beribadah, dan bertumbuh bersama.',
  misi: [
    'Menyajikan informasi asrama yang jelas dan mudah diakses.',
    'Mendampingi penghuni dalam kegiatan belajar, ibadah, dan sosial.',
    'Menjaga tata kelola asrama yang transparan dan terukur.',
  ],
}
