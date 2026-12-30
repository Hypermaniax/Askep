import { useMutation, useQueryClient } from '@tanstack/react-query'

import { deletePelanggaran } from '../api'

export function usePelanggaranActions() {
  const queryClient = useQueryClient()

  const remove = useMutation({
    mutationFn: (id: string) => deletePelanggaran(id),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['pelanggaran'] })
    },
  })

  return { remove }
}
