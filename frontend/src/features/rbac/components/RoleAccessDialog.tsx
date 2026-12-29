import { useMemo, useState } from 'react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { describeApiError } from '@/lib/api-errors'

import type { Role, RoleMenuAccess, RoleMenuGrant } from '../api'
import { useRoleActions } from '../hooks/useRoleActions'
import { useRoleMenus } from '../hooks/useRoleMenus'

type RoleAccessDialogProps = {
  role: Role
  open: boolean
  onOpenChange: (open: boolean) => void
  canManage: boolean
}

type GrantAction = 'can_view' | 'can_manage' | 'can_import' | 'can_export'

const ACTION_COLUMNS: Array<{ key: GrantAction; label: string }> = [
  { key: 'can_view', label: 'Lihat' },
  { key: 'can_manage', label: 'Kelola' },
  { key: 'can_import', label: 'Impor' },
  { key: 'can_export', label: 'Ekspor' },
]

function menuGrant(menu: RoleMenuAccess): RoleMenuGrant {
  return {
    menu_id: menu.menu_id,
    can_view: menu.can_view,
    can_manage: menu.can_manage,
    can_import: menu.can_import,
    can_export: menu.can_export,
  }
}

export function RoleAccessDialog({ role, open, onOpenChange, canManage }: RoleAccessDialogProps) {
  const query = useRoleMenus(role.id, open)
  const { replaceRoleMenus } = useRoleActions()
  const [edits, setEdits] = useState<Record<string, RoleMenuGrant>>({})
  const readOnly = !canManage || role.is_locked

  const menus = useMemo(
    () => (query.data?.menus ?? []).filter((menu) => menu.kode !== 'pengaturan.pengguna'),
    [query.data?.menus],
  )

  function effectiveGrant(menu: RoleMenuAccess): RoleMenuGrant {
    return edits[menu.menu_id] ?? menuGrant(menu)
  }

  function updateGrant(menu: RoleMenuAccess, action: GrantAction, checked: boolean) {
    setEdits((previous) => {
      const current = previous[menu.menu_id] ?? menuGrant(menu)
      const next: RoleMenuGrant = { ...current }
      if (action === 'can_view') {
        next.can_view = checked
        if (!checked) {
          next.can_manage = false
          next.can_import = false
          next.can_export = false
        }
      } else {
        next[action] = checked
        if (checked) next.can_view = true
      }
      return { ...previous, [menu.menu_id]: next }
    })
  }

  async function handleSave() {
    const payload = menus
      .map(effectiveGrant)
      .filter((grant) => grant.can_view || grant.can_manage || grant.can_import || grant.can_export)
    try {
      await replaceRoleMenus.mutateAsync({ roleId: role.id, grants: payload })
      onOpenChange(false)
    } catch {
      return
    }
  }

  const errorMessage = replaceRoleMenus.error
    ? describeApiError(replaceRoleMenus.error, 'Akses role gagal disimpan. Coba lagi.')
    : null

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => (!replaceRoleMenus.isPending ? onOpenChange(next) : undefined)}
    >
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-3xl">
        <DialogHeader>
          <DialogTitle>Akses menu — {role.nama}</DialogTitle>
          <DialogDescription>
            Centang aksi yang diizinkan untuk setiap menu di asrama aktif. Menu Manajemen Pengguna
            tidak dapat diberikan ke role asrama.
          </DialogDescription>
        </DialogHeader>

        {readOnly ? (
          <Alert>
            <AlertTitle>Mode baca</AlertTitle>
            <AlertDescription>
              {role.is_locked
                ? 'Role sistem terkunci dan tidak dapat diubah.'
                : 'Anda hanya dapat melihat akses role ini.'}
            </AlertDescription>
          </Alert>
        ) : null}

        {errorMessage ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal menyimpan akses</AlertTitle>
            <AlertDescription>{errorMessage}</AlertDescription>
          </Alert>
        ) : null}

        {query.isLoading ? (
          <LoadingState label="Memuat akses menu…" />
        ) : query.error ? (
          <QueryErrorState error={query.error} onRetry={() => void query.refetch()} />
        ) : (
          <div className="overflow-hidden rounded-base border-2 border-border bg-card">
            <Table>
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead>Menu</TableHead>
                  {ACTION_COLUMNS.map((column) => (
                    <TableHead key={column.key} className="text-center">
                      {column.label}
                    </TableHead>
                  ))}
                </TableRow>
              </TableHeader>
              <TableBody>
                {menus.map((menu) => {
                  const grant = effectiveGrant(menu)
                  const onlyView = menu.kode === 'audit'
                  return (
                    <TableRow key={menu.menu_id}>
                      <TableCell>
                        <div className="flex flex-col gap-1">
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="font-medium">{menu.label}</span>
                            {!menu.is_active ? <Badge variant="neutral">Nonaktif</Badge> : null}
                            {onlyView ? <Badge variant="outline">Hanya lihat</Badge> : null}
                          </div>
                          <span className="text-xs text-muted-foreground">
                            {menu.path ?? menu.kode}
                          </span>
                        </div>
                      </TableCell>
                      {ACTION_COLUMNS.map((column) => {
                        const disabled = readOnly || (column.key !== 'can_view' && onlyView)
                        return (
                          <TableCell key={column.key} className="text-center">
                            <Checkbox
                              id={`akses-${menu.menu_id}-${column.key}`}
                              aria-label={`${column.label} ${menu.label}`}
                              checked={grant[column.key]}
                              disabled={disabled}
                              onCheckedChange={(checked) =>
                                updateGrant(menu, column.key, checked === true)
                              }
                            />
                          </TableCell>
                        )
                      })}
                    </TableRow>
                  )
                })}
              </TableBody>
            </Table>
          </div>
        )}

        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            onClick={() => onOpenChange(false)}
            disabled={replaceRoleMenus.isPending}
          >
            {readOnly ? 'Tutup' : 'Batal'}
          </Button>
          {!readOnly ? (
            <Button
              type="button"
              onClick={() => void handleSave()}
              disabled={replaceRoleMenus.isPending || query.isLoading || Boolean(query.error)}
            >
              {replaceRoleMenus.isPending ? 'Menyimpan…' : 'Simpan akses'}
            </Button>
          ) : null}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
