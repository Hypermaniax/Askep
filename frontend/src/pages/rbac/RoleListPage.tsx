import { Plus } from 'lucide-react'
import { useCallback, useState } from 'react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { ConfirmDialog } from '@/components/ui/confirm-dialog'
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import type { Role } from '@/features/rbac/api'
import { RoleAccessDialog } from '@/features/rbac/components/RoleAccessDialog'
import { RoleFormDialog } from '@/features/rbac/components/RoleFormDialog'
import { RoleMembersDialog } from '@/features/rbac/components/RoleMembersDialog'
import { RoleTable } from '@/features/rbac/components/RoleTable'
import { useRoleActions } from '@/features/rbac/hooks/useRoleActions'
import { useRoleList } from '@/features/rbac/hooks/useRoleList'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { usePageMeta } from '@/hooks/usePageMeta'
import { usePermissions } from '@/hooks/usePermissions'
import { describeApiError } from '@/lib/api-errors'

type FormState = {
  role: Role | null
}

export function RoleListPage() {
  usePageMeta({
    title: 'Role & Akses — Askep',
    description: 'Kelola role dan hak akses menu per asrama.',
  })

  const { activeAsrama, activeAsramaId, allAsrama } = useActiveAsrama()
  const { canManage } = usePermissions()
  const { items, isLoading, isFetching, error, refetch } = useRoleList()
  const { deleteRole } = useRoleActions()
  const [formState, setFormState] = useState<FormState | null>(null)
  const [accessRole, setAccessRole] = useState<Role | null>(null)
  const [membersRole, setMembersRole] = useState<Role | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<Role | null>(null)

  const canWrite = canManage('pengaturan.role') && !allAsrama && Boolean(activeAsrama)

  const openCreate = useCallback(() => setFormState({ role: null }), [])
  const openEdit = useCallback((role: Role) => setFormState({ role }), [])
  const closeForm = useCallback(() => setFormState(null), [])
  const openAccess = useCallback((role: Role) => setAccessRole(role), [])
  const openMembers = useCallback((role: Role) => setMembersRole(role), [])
  const openDelete = useCallback((role: Role) => setDeleteTarget(role), [])
  const closeDelete = useCallback(
    (open: boolean) => {
      if (!open) {
        setDeleteTarget(null)
        deleteRole.reset()
      }
    },
    [deleteRole],
  )

  const handleDelete = useCallback(async () => {
    if (!deleteTarget) return
    try {
      await deleteRole.mutateAsync(deleteTarget.id)
      setDeleteTarget(null)
    } catch {
      return
    }
  }, [deleteTarget, deleteRole])

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Pengaturan
          </p>
          <PixelHeading as="h1" size="lg">
            Role &amp; Akses
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Buat role per asrama, atur akses menu daun, dan kelola anggota role.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {activeAsrama ? (
            <Badge variant="outline">Asrama aktif: {activeAsrama.nama}</Badge>
          ) : (
            <Badge variant="secondary">Semua Asrama</Badge>
          )}
          {canWrite && activeAsramaId ? (
            <Button type="button" onClick={openCreate}>
              <Plus aria-hidden="true" />
              Tambah role
            </Button>
          ) : null}
        </div>
      </header>

      {!activeAsramaId ? (
        <Empty>
          <EmptyHeader>
            <EmptyTitle>Pilih asrama aktif terlebih dahulu</EmptyTitle>
            <EmptyDescription>
              Role dan akses dikelola per asrama. Pilih satu asrama di pemilih asrama pada header
              untuk mulai mengelola role.
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <>
          {!canWrite ? (
            <Alert>
              <AlertTitle>Mode baca</AlertTitle>
              <AlertDescription>
                Anda hanya dapat melihat role, akses, dan anggota. Aksi ubah disembunyikan.
              </AlertDescription>
            </Alert>
          ) : null}

          {isLoading ? (
            <LoadingState label="Memuat role…" />
          ) : error ? (
            <QueryErrorState error={error} onRetry={() => void refetch()} />
          ) : (
            <RoleTable
              items={items}
              canManage={canWrite}
              onEdit={openEdit}
              onDelete={openDelete}
              onAccess={openAccess}
              onMembers={openMembers}
            />
          )}
        </>
      )}

      {formState && activeAsramaId ? (
        <RoleFormDialog
          key={formState.role?.id ?? 'new'}
          open
          asramaId={activeAsramaId}
          role={formState.role}
          onOpenChange={(open) => (!open ? closeForm() : undefined)}
        />
      ) : null}

      {accessRole ? (
        <RoleAccessDialog
          key={accessRole.id}
          open
          role={accessRole}
          canManage={canWrite}
          onOpenChange={(open) => (!open ? setAccessRole(null) : undefined)}
        />
      ) : null}

      {membersRole ? (
        <RoleMembersDialog
          key={membersRole.id}
          open
          role={membersRole}
          canManage={canWrite}
          onOpenChange={(open) => (!open ? setMembersRole(null) : undefined)}
        />
      ) : null}

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        onOpenChange={closeDelete}
        title="Hapus role?"
        description={
          deleteTarget
            ? `Role “${deleteTarget.nama}” akan dihapus. Penghapusan gagal jika role masih dipakai anggota.`
            : ''
        }
        confirmLabel="Hapus role"
        onConfirm={() => void handleDelete()}
        isPending={deleteRole.isPending}
        errorMessage={
          deleteRole.error
            ? describeApiError(deleteRole.error, 'Role gagal dihapus. Coba lagi.')
            : null
        }
      />

      {isFetching && !isLoading ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}
    </div>
  )
}
