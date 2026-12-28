import { Link, NavLink, Outlet } from 'react-router-dom'

import { PixelHeading } from '@/components/ui/pixel-heading'
import { cn } from '@/lib/utils'

const publicNav = [
  { to: '/', label: 'Beranda', end: true },
  { to: '/berita', label: 'Berita', end: false },
  { to: '/kegiatan', label: 'Kegiatan', end: false },
]

export function PublicLayout() {
  return (
    <div className="flex min-h-screen flex-col">
      <header className="border-b-2 border-foreground bg-card">
        <div className="mx-auto flex w-full max-w-6xl flex-wrap items-center justify-between gap-4 px-4 py-4 sm:px-6">
          <Link to="/" className="focus-visible:outline-none">
            <PixelHeading as="p" size="sm" className="text-xl">
              ASKEP
            </PixelHeading>
          </Link>
          <nav aria-label="Navigasi publik" className="flex items-center gap-1 sm:gap-2">
            {publicNav.map((item) => (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) =>
                  cn(
                    'rounded-[var(--radius)] border-2 border-transparent px-3 py-1.5 text-sm font-medium text-foreground transition-colors duration-150 outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background',
                    isActive &&
                      'border-foreground bg-primary text-primary-foreground shadow-hard-sm',
                  )
                }
              >
                {item.label}
              </NavLink>
            ))}
            <NavLink
              to="/dashboard"
              className="ml-1 rounded-[var(--radius)] border-2 border-foreground bg-card px-3 py-1.5 text-sm font-semibold text-foreground shadow-hard-sm transition-[transform,box-shadow,background-color] duration-150 outline-none hover:-translate-y-0.5 hover:bg-accent hover:shadow-hard focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background motion-reduce:transition-none motion-reduce:hover:translate-y-0"
            >
              Area Internal
            </NavLink>
          </nav>
        </div>
      </header>
      <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-8 sm:px-6 sm:py-12">
        <Outlet />
      </main>
      <footer className="border-t-2 border-foreground bg-card">
        <div className="mx-auto flex w-full max-w-6xl flex-col gap-1 px-4 py-4 text-sm text-muted-foreground sm:flex-row sm:items-center sm:justify-between sm:px-6">
          <p>Askep — Manajemen Asrama Kepulauan Riau</p>
          <p>Portal informasi dan manajemen asrama.</p>
        </div>
      </footer>
    </div>
  )
}
