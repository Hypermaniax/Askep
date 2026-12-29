import { useMutation, useQueryClient } from '@tanstack/react-query'

import { updateKamar } from '../api'

export function useKamarActions() {
  const queryClient = useQueryClient()
  const setActive = useMutation({
    mutationFn: ({ id, isActive }: { id: string; isActive: boolean }) =>
      updateKamar(id, { is_active: isActive }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['kamar'] })
      void queryClient.invalidateQueries({ queryKey: ['warga'] })
    },
  })

  return { setActive }
}
