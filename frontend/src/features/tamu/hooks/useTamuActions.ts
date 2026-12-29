import { useMutation, useQueryClient } from '@tanstack/react-query'

import { updateTamu, type TamuCheckOutPayload, type TamuPayload } from '../api'

export function useTamuActions() {
  const queryClient = useQueryClient()
  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['tamu'] })
  }

  const checkOut = useMutation({
    mutationFn: ({
      id,
      payload,
    }: {
      id: string
      payload: Partial<TamuPayload> & Partial<TamuCheckOutPayload>
    }) => updateTamu(id, payload),
    onSuccess: invalidate,
  })

  return { checkOut }
}
