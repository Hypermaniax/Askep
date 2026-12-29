import { useMutation, useQueryClient } from '@tanstack/react-query'

import { deletePengumuman, publishPengumuman, unpublishPengumuman } from '../api'

export function usePengumumanActions() {
  const queryClient = useQueryClient()
  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['pengumuman'] })
  }

  const publish = useMutation({
    mutationFn: (id: string) => publishPengumuman(id),
    onSuccess: invalidate,
  })

  const unpublish = useMutation({
    mutationFn: (id: string) => unpublishPengumuman(id),
    onSuccess: invalidate,
  })

  const remove = useMutation({
    mutationFn: (id: string) => deletePengumuman(id),
    onSuccess: invalidate,
  })

  return { publish, unpublish, remove }
}
