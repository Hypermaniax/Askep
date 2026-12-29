import { useState } from 'react'

import { KamarDetailDialog } from '@/features/kamar/components/KamarDetailDialog'
import { KamarManagerView } from '@/features/kamar/components/KamarManagerView'
import { useKamarList } from '@/features/kamar/hooks/useKamarList'
import type { Kamar } from '@/features/kamar/api'
import { PindahKamarDialog } from '@/features/warga/components/PindahKamarDialog'
import type { KamarOccupant } from '@/features/kamar/components/KamarDetailDialog'
import { useWargaList } from '@/features/warga/hooks/useWargaList'
import { useActiveAsrama } from '@/hooks/useActiveAsrama'
import { usePageMeta } from '@/hooks/usePageMeta'
import { usePermissions } from '@/hooks/usePermissions'

type MoveTarget = {
  occupant: KamarOccupant
  kamar: Kamar
}

export function KamarPage() {
  usePageMeta({
    title: 'Kamar — Askep',
    description: 'Kelola kamar, kapasitas, penghuni aktif, dan pindah kamar.',
  })

  const { activeAsramaId, allAsrama } = useActiveAsrama()
  const { canManage, canView } = usePermissions()
  const [detailKamar, setDetailKamar] = useState<Kamar | null>(null)
  const [moveTarget, setMoveTarget] = useState<MoveTarget | null>(null)

  const canViewResidents = canView('data_warga')
  const canWriteResident = canManage('data_warga') && !allAsrama && Boolean(activeAsramaId)

  const {
    items: occupants,
    isLoading: occupantsLoading,
    error: occupantsError,
    refetch: refetchOccupants,
  } = useWargaList({
    kamarId: detailKamar?.id ?? '',
    status: 'active',
    page: 1,
    perPage: 100,
    enabled: Boolean(detailKamar) && canViewResidents,
  })

  const {
    items: kamarOptions,
    isLoading: kamarOptionsLoading,
    error: kamarOptionsError,
    refetch: refetchKamarOptions,
  } = useKamarList({ page: 1, perPage: 100, enabled: Boolean(moveTarget) })

  return (
    <>
      <KamarManagerView onOpenDetail={setDetailKamar} />

      {detailKamar ? (
        <KamarDetailDialog
          key={detailKamar.id}
          kamarId={detailKamar.id}
          open
          onOpenChange={(open) => {
            if (!open) setDetailKamar(null)
          }}
          canWrite={canWriteResident}
          canViewOccupants={canViewResidents}
          occupants={occupants}
          occupantsLoading={occupantsLoading}
          occupantsError={occupantsError}
          onRetryOccupants={() => void refetchOccupants()}
          onStartMove={(occupant) => {
            setMoveTarget({ occupant, kamar: detailKamar })
            setDetailKamar(null)
          }}
        />
      ) : null}

      {moveTarget ? (
        <PindahKamarDialog
          key={moveTarget.occupant.id}
          warga={{
            id: moveTarget.occupant.id,
            nama: moveTarget.occupant.nama,
            kamar_id: moveTarget.kamar.id,
            kamar_kode: moveTarget.kamar.kode,
          }}
          kamars={kamarOptions}
          kamarsLoading={kamarOptionsLoading}
          kamarsError={kamarOptionsError}
          onRetryKamars={() => void refetchKamarOptions()}
          open
          onOpenChange={(open) => {
            if (!open) setMoveTarget(null)
          }}
        />
      ) : null}
    </>
  )
}
