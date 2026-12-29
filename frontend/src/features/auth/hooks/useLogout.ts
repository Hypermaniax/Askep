import { useMutation, useQueryClient } from '@tanstack/react-query'

import { clearAuthClientState } from '@/lib/auth-storage'
import { isUnauthorizedError, logout } from '../api'
import { getApiErrorMessage } from '../errors'

export function useLogout() {
  const queryClient = useQueryClient()
  const mutation = useMutation({
    mutationFn: logout,
    onSuccess: () => {
      clearAuthClientState(queryClient)
    },
    onError: (error) => {
      if (isUnauthorizedError(error)) {
        clearAuthClientState(queryClient)
      }
    },
  })

  return {
    logout: (options?: { onSuccess?: () => void }) =>
      mutation.mutate(undefined, { onSuccess: options?.onSuccess }),
    isPending: mutation.isPending,
    errorMessage: getApiErrorMessage(mutation.error, 'Gagal keluar. Coba lagi.'),
  }
}
