import { Route, Routes, useLocation } from 'react-router-dom'

import { InternalLayout } from '@/components/layout/InternalLayout'
import { PublicLayout } from '@/components/layout/PublicLayout'
import { LoginPage } from '@/pages/auth/LoginPage'
import { RegisterPage } from '@/pages/auth/RegisterPage'
import { BerandaPage } from '@/pages/beranda/BerandaPage'
import { BeritaDetailPage } from '@/pages/beranda/BeritaDetailPage'
import { BeritaPublikPage } from '@/pages/beranda/BeritaPublikPage'
import { KegiatanPublikPage } from '@/pages/beranda/KegiatanPublikPage'
import { AsramaListPage } from '@/pages/asrama/AsramaListPage'
import { DashboardPage } from '@/pages/dashboard/DashboardPage'
import { KamarPage } from '@/pages/kamar/KamarPage'
import { PembayaranPage } from '@/pages/keuangan/PembayaranPage'
import { TagihanPage } from '@/pages/keuangan/TagihanPage'
import { ModulePlaceholderPage } from '@/pages/ModulePlaceholderPage'
import { NotFoundPage } from '@/pages/NotFoundPage'
import { PendaftaranPage } from '@/pages/pendaftaran/PendaftaranPage'
import { ChangePasswordPage } from '@/pages/profile/ChangePasswordPage'
import { ProfilePage } from '@/pages/profile/ProfilePage'
import { DataWargaPage } from '@/pages/warga/DataWargaPage'
import { InventarisPage } from '@/pages/inventaris/InventarisPage'
import { KegiatanPage } from '@/pages/kegiatan/KegiatanPage'
import { KegiatanDetailPage } from '@/pages/kegiatan/KegiatanDetailPage'
import { TamuPage } from '@/pages/tamu/TamuPage'
import { PengumumanPage } from '@/pages/pengumuman/PengumumanPage'
import { LaporanPage } from '@/pages/laporan/LaporanPage'
import { AuditPage } from '@/pages/audit/AuditPage'
import { PenggunaPage } from '@/pages/pengguna/PenggunaPage'
import { PengaduanPage } from '@/pages/pengaduan/PengaduanPage'
import { PelanggaranPage } from '@/pages/pelanggaran/PelanggaranPage'
import { MenuListPage } from '@/pages/rbac/MenuListPage'
import { RoleListPage } from '@/pages/rbac/RoleListPage'
import { RequireAuth, RequireGuest, RequirePermission } from '@/routes/guards'
import { placeholderModules } from '@/routes/placeholder-modules'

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
          <Route
            path="registrations"
            element={
              <RequirePermission menuKode="pendaftaran">
                <PendaftaranPage />
              </RequirePermission>
            }
          />
          <Route
            path="rooms"
            element={
              <RequirePermission menuKode="kamar">
                <KamarPage />
              </RequirePermission>
            }
          />
          <Route
            path="residents"
            element={
              <RequirePermission menuKode="data_warga">
                <DataWargaPage />
              </RequirePermission>
            }
          />
          <Route
            path="announcements"
            element={
              <RequirePermission menuKode="pengumuman">
                <PengumumanPage />
              </RequirePermission>
            }
          />
          <Route
            path="guest-book"
            element={
              <RequirePermission menuKode="buku_tamu">
                <TamuPage />
              </RequirePermission>
            }
          />
          <Route
            path="complaints"
            element={
              <RequirePermission menuKode="pengaduan">
                <PengaduanPage />
              </RequirePermission>
            }
          />
          <Route
            path="violations"
            element={
              <RequirePermission menuKode="pelanggaran">
                <PelanggaranPage />
              </RequirePermission>
            }
          />
          <Route
            path="reports"
            element={
              <RequirePermission menuKode="laporan">
                <LaporanPage />
              </RequirePermission>
            }
          />
          <Route
            path="audit"
            element={
              <RequirePermission menuKode="audit">
                <AuditPage />
              </RequirePermission>
            }
          />
          <Route
            path="activity-attendance"
            element={
              <RequirePermission menuKode="absensi_kegiatan">
                <KegiatanPage />
              </RequirePermission>
            }
          />
          <Route
            path="activity-attendance/:id"
            element={
              <RequirePermission menuKode="absensi_kegiatan">
                <KegiatanDetailPage />
              </RequirePermission>
            }
          />
          <Route
            path="inventory"
            element={
              <RequirePermission menuKode="inventaris">
                <InventarisPage />
              </RequirePermission>
            }
          />
          <Route
            path="finance/bills"
            element={
              <RequirePermission menuKode="keuangan.tagihan">
                <TagihanPage />
              </RequirePermission>
            }
          />
          <Route
            path="finance/payments"
            element={
              <RequirePermission menuKode="keuangan.pembayaran">
                <PembayaranPage />
              </RequirePermission>
            }
          />
          {placeholderModules.map((module) => (
            <Route
              key={module.path}
              path={module.path}
              element={
                <RequirePermission menuKode={module.menuKode}>
                  <ModulePlaceholderPage title={module.title} />
                </RequirePermission>
              }
            />
          ))}
          <Route
            path="settings/dormitories"
            element={
              <RequirePermission menuKode="pengaturan.asrama">
                <AsramaListPage />
              </RequirePermission>
            }
          />
          <Route
            path="settings/roles"
            element={
              <RequirePermission menuKode="pengaturan.role">
                <RoleListPage />
              </RequirePermission>
            }
          />
          <Route
            path="settings/menus"
            element={
              <RequirePermission menuKode="pengaturan.menu">
                <MenuListPage />
              </RequirePermission>
            }
          />
          <Route
            path="settings/users"
            element={
              <RequirePermission menuKode="pengaturan.pengguna">
                <PenggunaPage />
              </RequirePermission>
            }
          />
        </Route>
      </Route>
      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  )
}
