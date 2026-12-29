import type { MenuItem } from './api'

export type MenuDisplayRow = MenuItem & {
  kind: 'group' | 'leaf'
  groupLabel: string
}

function sortMenuItems(a: MenuItem, b: MenuItem): number {
  if (a.urutan === b.urutan) return a.kode.localeCompare(b.kode)
  return a.urutan - b.urutan
}

export function buildMenuRows(menus: MenuItem[]): MenuDisplayRow[] {
  const roots = menus.filter((item) => item.parent_id === null).sort(sortMenuItems)
  const leaves = menus.filter((item) => item.parent_id !== null)
  const rows: MenuDisplayRow[] = []
  const groupedParents = new Set<string>()

  for (const root of roots) {
    if (root.path) {
      rows.push({ ...root, kind: 'leaf', groupLabel: 'Umum' })
      continue
    }
    rows.push({ ...root, kind: 'group', groupLabel: root.label })
    const children = leaves.filter((item) => item.parent_id === root.id).sort(sortMenuItems)
    children.forEach((child) => {
      groupedParents.add(child.id)
      rows.push({ ...child, kind: 'leaf', groupLabel: root.label })
    })
  }

  const orphanLeaves = leaves.filter((item) => !groupedParents.has(item.id)).sort(sortMenuItems)
  orphanLeaves.forEach((item) => {
    rows.push({ ...item, kind: 'leaf', groupLabel: 'Lainnya' })
  })

  return rows
}
