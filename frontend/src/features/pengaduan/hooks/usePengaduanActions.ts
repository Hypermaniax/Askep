import { useMutation, useQueryClient } from '@tanstack/react-query'

import { updatePengaduanStatus, type PengaduanStatusPayload } from '../api'

export function usePengaduanActions() {
  const queryClient = useQueryClient()

  const updateStatus = useMutation({
    mutationFn: ({ id, payload }: { id: string; payload: PengaduanStatusPayload }) =>
      updatePengaduanStatus(id, payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['pengaduan'] })
    },
  })

  return { updateStatus }
}
