import { useMutation, useQueryClient } from '@tanstack/react-query'

import { checkInWarga, checkOutWarga, pindahKamarWarga } from '../api'

export function useWargaActions() {
  const queryClient = useQueryClient()
  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['warga'] })
    void queryClient.invalidateQueries({ queryKey: ['kamar'] })
  }

  const checkIn = useMutation({
    mutationFn: ({ id, kamarId }: { id: string; kamarId: string }) => checkInWarga(id, kamarId),
    onSuccess: invalidate,
  })

  const checkOut = useMutation({
    mutationFn: (id: string) => checkOutWarga(id),
    onSuccess: invalidate,
  })

  const pindahKamar = useMutation({
    mutationFn: ({
      id,
      kamarTujuanId,
      alasan,
    }: {
      id: string
      kamarTujuanId: string
      alasan: string
    }) => pindahKamarWarga(id, kamarTujuanId, alasan),
    onSuccess: invalidate,
  })

  return { checkIn, checkOut, pindahKamar }
}
