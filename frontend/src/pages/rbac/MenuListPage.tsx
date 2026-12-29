import { useCallback } from 'react'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { MenuTable } from '@/features/rbac/components/MenuTable'
import { useMenuActions } from '@/features/rbac/hooks/useMenuActions'
import { useMenuList } from '@/features/rbac/hooks/useMenuList'
import type { MenuDisplayRow } from '@/features/rbac/utils'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { usePageMeta } from '@/hooks/usePageMeta'
import { usePermissions } from '@/hooks/usePermissions'
import { describeApiError } from '@/lib/api-errors'

export function MenuListPage() {
  usePageMeta({
    title: 'Manajemen Menu — Askep',
    description: 'Atur menu yang tampil atau disembunyikan di seluruh area internal.',
  })

  const { activeAsrama, activeAsramaId, allAsrama } = useActiveAsrama()
  const { canManage } = usePermissions()
  const { items, isLoading, isFetching, error, refetch } = useMenuList()
  const { updateMenu } = useMenuActions()

  const canWrite = canManage('pengaturan.menu') && !allAsrama && Boolean(activeAsramaId)
  const pendingId = updateMenu.isPending ? (updateMenu.variables?.menuId ?? null) : null

  const handleToggle = useCallback(
    (item: MenuDisplayRow, active: boolean) => {
      updateMenu.mutate({ menuId: item.id, isActive: active })
    },
    [updateMenu],
  )

  const errorMessage = updateMenu.error
    ? describeApiError(updateMenu.error, 'Status menu gagal diperbarui. Coba lagi.')
    : null

  return (
    <div className="flex flex-col gap-6">
      <header className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-2">
          <p className="font-display text-xs tracking-[0.16em] text-primary uppercase">
            Pengaturan
          </p>
          <PixelHeading as="h1" size="lg">
            Manajemen Menu
          </PixelHeading>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Tampilkan atau sembunyikan menu tanpa menghapus data menu. Perubahan memengaruhi sidebar
            pengguna sesuai izin role.
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {activeAsrama ? (
            <Badge variant="outline">Asrama aktif: {activeAsrama.nama}</Badge>
          ) : (
            <Badge variant="secondary">Semua Asrama</Badge>
          )}
        </div>
      </header>

      {allAsrama ? (
        <Alert>
          <AlertTitle>Mode Semua Asrama</AlertTitle>
          <AlertDescription>
            Anda dapat melihat daftar menu, tetapi toggle hanya tersedia setelah memilih asrama
            aktif.
          </AlertDescription>
        </Alert>
      ) : !canWrite ? (
        <Alert>
          <AlertTitle>Mode baca</AlertTitle>
          <AlertDescription>
            Anda hanya dapat melihat daftar menu. Toggle tampil/sembunyi disembunyikan.
          </AlertDescription>
        </Alert>
      ) : (
        <Alert>
          <AlertTitle>Tidak ada aksi hapus</AlertTitle>
          <AlertDescription>
            Menu hanya dapat ditampilkan atau disembunyikan. Menu tersembunyi tidak muncul di
            sidebar dan ditolak middleware server.
          </AlertDescription>
        </Alert>
      )}

      {errorMessage ? (
        <Alert variant="destructive">
          <AlertTitle>Gagal memperbarui menu</AlertTitle>
          <AlertDescription>{errorMessage}</AlertDescription>
        </Alert>
      ) : null}

      {isLoading ? (
        <LoadingState label="Memuat menu…" />
      ) : error ? (
        <QueryErrorState error={error} onRetry={() => void refetch()} />
      ) : (
        <MenuTable
          items={items}
          canManage={canWrite}
          pendingId={pendingId}
          onToggle={handleToggle}
        />
      )}

      {isFetching && !isLoading ? (
        <p className="text-xs text-muted-foreground" role="status">
          Memperbarui data…
        </p>
      ) : null}
    </div>
  )
}
