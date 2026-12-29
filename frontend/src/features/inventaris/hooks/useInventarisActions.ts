import { useMutation, useQueryClient } from '@tanstack/react-query'

import { deleteInventaris } from '../api'

export function useInventarisActions() {
  const queryClient = useQueryClient()
  const remove = useMutation({
    mutationFn: (id: string) => deleteInventaris(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['inventaris'] })
    },
  })

  return { remove }
}
