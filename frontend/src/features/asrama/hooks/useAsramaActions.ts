import { useMutation, useQueryClient } from '@tanstack/react-query'

import { deleteAsrama } from '../api'

export function useAsramaActions() {
  const queryClient = useQueryClient()
  const removeAsrama = useMutation({
    mutationFn: (id: string) => deleteAsrama(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['asrama'] })
      void queryClient.invalidateQueries({ queryKey: ['auth'] })
    },
  })

  return { removeAsrama }
}
