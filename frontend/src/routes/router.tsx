import { createBrowserRouter } from 'react-router-dom'

import { InternalLayout } from '@/components/layout/InternalLayout'
import { PublicLayout } from '@/components/layout/PublicLayout'
import { BerandaPage } from '@/pages/beranda/BerandaPage'
import { BeritaDetailPage } from '@/pages/beranda/BeritaDetailPage'
import { BeritaPublikPage } from '@/pages/beranda/BeritaPublikPage'
import { KegiatanPublikPage } from '@/pages/beranda/KegiatanPublikPage'
import { DashboardPage } from '@/pages/dashboard/DashboardPage'
import { NotFoundPage } from '@/pages/NotFoundPage'

export const router = createBrowserRouter([
  {
    element: <PublicLayout />,
    children: [
      { index: true, element: <BerandaPage /> },
      { path: 'berita', element: <BeritaPublikPage /> },
      { path: 'berita/:slug', element: <BeritaDetailPage /> },
      { path: 'kegiatan', element: <KegiatanPublikPage /> },
    ],
  },
  {
    path: 'dashboard',
    element: <InternalLayout />,
    children: [{ index: true, element: <DashboardPage /> }],
  },
  { path: '*', element: <NotFoundPage /> },
])
