import { useMutation, useQueryClient } from '@tanstack/react-query'

import { deleteKegiatan, deleteKegiatanCover, upsertAbsensi, type StatusKehadiran } from '../api'

export function useKegiatanActions() {
  const queryClient = useQueryClient()
  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['kegiatan'] })
  }

  const remove = useMutation({
    mutationFn: (id: string) => deleteKegiatan(id),
    onSuccess: invalidate,
  })

  const removeCover = useMutation({
    mutationFn: (id: string) => deleteKegiatanCover(id),
    onSuccess: invalidate,
  })

  const upsert = useMutation({
    mutationFn: ({
      kegiatanId,
      userId,
      status,
    }: {
      kegiatanId: string
      userId: string
      status: StatusKehadiran
    }) => upsertAbsensi(kegiatanId, userId, status),
    onSuccess: invalidate,
  })

  return { remove, removeCover, upsert }
}
