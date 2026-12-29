import { useMutation, useQueryClient } from '@tanstack/react-query'

import { updateMenuActive } from '../api'

export function useMenuActions() {
  const queryClient = useQueryClient()
  const updateMenu = useMutation({
    mutationFn: ({ menuId, isActive }: { menuId: string; isActive: boolean }) =>
      updateMenuActive(menuId, isActive),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['rbac'] })
      void queryClient.invalidateQueries({ queryKey: ['auth'] })
    },
  })

  return { updateMenu }
}
