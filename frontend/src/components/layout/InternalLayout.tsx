import { Link, NavLink, Outlet } from 'react-router-dom'

import { PixelHeading } from '@/components/ui/pixel-heading'
import { cn } from '@/lib/utils'

const internalNav = [{ to: '/dashboard', label: 'Dashboard', end: true }]

export function InternalLayout() {
  return (
    <div className="flex min-h-screen flex-col md:flex-row">
      <aside className="border-b-2 border-foreground bg-card p-4 md:min-h-screen md:w-64 md:shrink-0 md:border-r-2 md:border-b-0">
        <div className="flex flex-col gap-6">
          <Link to="/" className="focus-visible:outline-none">
            <PixelHeading as="p" size="sm" className="text-xl">
              ASKEP
            </PixelHeading>
          </Link>
          <nav aria-label="Navigasi internal" className="flex flex-row gap-2 md:flex-col">
            {internalNav.map((item) => (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) =>
                  cn(
                    'rounded-[var(--radius)] border-2 border-transparent px-3 py-2 text-sm font-medium text-foreground transition-colors duration-150 outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background',
                    isActive &&
                      'border-foreground bg-primary text-primary-foreground shadow-hard-sm',
                  )
                }
              >
                {item.label}
              </NavLink>
            ))}
          </nav>
          <p className="hidden text-xs leading-relaxed text-muted-foreground md:block">
            Menu internal akan dimuat dari server sesuai peran dan asrama aktif.
          </p>
        </div>
      </aside>
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="border-b-2 border-foreground bg-card px-4 py-4 sm:px-6">
          <p className="text-sm text-muted-foreground">Area internal</p>
        </header>
        <main className="flex-1 px-4 py-6 sm:px-6">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
