import { NavLink, useLocation } from 'react-router-dom'

import { cn } from '@/lib/utils'
import type { MeMenuItem } from '@/features/auth/api'

function isPathActive(path: string, pathname: string): boolean {
  return pathname === path || pathname.startsWith(`${path}/`)
}

function menuHasActivePath(item: MeMenuItem, pathname: string): boolean {
  if (item.path && isPathActive(item.path, pathname)) return true
  return (item.children ?? []).some((child) => menuHasActivePath(child, pathname))
}

const linkClass = ({ isActive }: { isActive: boolean }) =>
  cn(
    'block rounded-[var(--radius)] border-2 border-transparent px-3 py-2 text-sm font-medium text-foreground transition-colors duration-150 outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background',
    isActive && 'border-foreground bg-primary text-primary-foreground shadow-hard-sm',
  )

function MenuNode({ item, pathname }: { item: MeMenuItem; pathname: string }) {
  if (item.children?.length) {
    const active = menuHasActivePath(item, pathname)
    return (
      <details open={active || undefined} className="group">
        <summary className="flex cursor-pointer list-none items-center justify-between rounded-[var(--radius)] border-2 border-transparent px-3 py-2 font-display text-xs tracking-[0.12em] text-muted-foreground uppercase outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background [&::-webkit-details-marker]:hidden">
          {item.label}
          <span
            aria-hidden="true"
            className="text-[10px] transition-transform group-open:rotate-90"
          >
            ▶
          </span>
        </summary>
        <div className="mt-1 ml-3 flex flex-col gap-1 border-l-2 border-border pl-2">
          {item.children.map((child) => (
            <MenuNode key={child.id} item={child} pathname={pathname} />
          ))}
        </div>
      </details>
    )
  }

  if (!item.path) return null
  return (
    <NavLink to={item.path} end className={linkClass}>
      {item.label}
    </NavLink>
  )
}

export function InternalSidebarNav({ menus }: { menus: MeMenuItem[] }) {
  const { pathname } = useLocation()

  if (menus.length === 0) {
    return <p className="text-xs text-muted-foreground">Belum ada menu yang tersedia.</p>
  }

  return (
    <nav aria-label="Navigasi internal" className="flex flex-col gap-1">
      {menus.map((item) => (
        <MenuNode key={item.id} item={item} pathname={pathname} />
      ))}
    </nav>
  )
}
