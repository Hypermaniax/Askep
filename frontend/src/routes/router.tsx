import { Route, Routes, useLocation } from 'react-router-dom'

import { InternalLayout } from '@/components/layout/InternalLayout'
import { PublicLayout } from '@/components/layout/PublicLayout'
import { LoginPage } from '@/pages/auth/LoginPage'
import { RegisterPage } from '@/pages/auth/RegisterPage'
import { BerandaPage } from '@/pages/beranda/BerandaPage'
import { BeritaDetailPage } from '@/pages/beranda/BeritaDetailPage'
import { BeritaPublikPage } from '@/pages/beranda/BeritaPublikPage'
import { KegiatanPublikPage } from '@/pages/beranda/KegiatanPublikPage'
import { DashboardPage } from '@/pages/dashboard/DashboardPage'
import { NotFoundPage } from '@/pages/NotFoundPage'
import { ChangePasswordPage } from '@/pages/profile/ChangePasswordPage'
import { ProfilePage } from '@/pages/profile/ProfilePage'
import { RequireAuth, RequireGuest } from '@/routes/guards'

type BackgroundLocationState = {
  backgroundLocation?: {
    pathname: string
    search: string
    hash: string
    state: unknown
    key: string
  }
}

export function AppRoutes() {
  const location = useLocation()
  const backgroundLocation = (location.state as BackgroundLocationState | null)?.backgroundLocation
  const isAuthRoute = location.pathname === '/login' || location.pathname === '/register'

  if (backgroundLocation && isAuthRoute) {
    return (
      <>
        <Routes location={backgroundLocation}>
          <Route element={<PublicLayout />}>
            <Route index element={<BerandaPage />} />
            <Route path="news" element={<BeritaPublikPage />} />
            <Route path="news/:slug" element={<BeritaDetailPage />} />
            <Route path="activities" element={<KegiatanPublikPage />} />
          </Route>
        </Routes>
        <Routes>
          <Route element={<RequireGuest />}>
            <Route path="/login" element={<LoginPage />} />
            <Route path="/register" element={<RegisterPage />} />
          </Route>
        </Routes>
      </>
    )
  }

  return (
    <Routes>
      <Route element={<PublicLayout />}>
        <Route index element={<BerandaPage />} />
        <Route path="news" element={<BeritaPublikPage />} />
        <Route path="news/:slug" element={<BeritaDetailPage />} />
        <Route path="activities" element={<KegiatanPublikPage />} />
        <Route element={<RequireGuest />}>
          <Route path="login" element={<LoginPage />} />
          <Route path="register" element={<RegisterPage />} />
        </Route>
      </Route>
      <Route element={<RequireAuth />}>
        <Route element={<InternalLayout />}>
          <Route path="dashboard" element={<DashboardPage />} />
          <Route path="profile" element={<ProfilePage />} />
          <Route path="profile/password" element={<ChangePasswordPage />} />
        </Route>
      </Route>
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  )
}
