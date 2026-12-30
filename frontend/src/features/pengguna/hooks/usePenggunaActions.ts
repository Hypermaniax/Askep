import { useMutation, useQueryClient } from '@tanstack/react-query'

import {
  resetPasswordPengguna,
  revokePenggunaSessions,
  setPenggunaActive,
  type Pengguna,
  type ResetPasswordResponse,
  type RevokeSessionsResponse,
} from '../api'
import { penggunaKeys } from '../query-keys'

type SetActiveVariables = {
  id: string
  active: boolean
}

export function usePenggunaActions() {
  const queryClient = useQueryClient()
  const invalidate = () => queryClient.invalidateQueries({ queryKey: penggunaKeys.all })

  const resetPassword = useMutation<ResetPasswordResponse, Error, string>({
    mutationFn: (id) => resetPasswordPengguna(id),
    onSuccess: () => {
      void invalidate()
    },
  })

  const setActive = useMutation<Pengguna, Error, SetActiveVariables>({
    mutationFn: ({ id, active }) => setPenggunaActive(id, active),
    onSuccess: () => {
      void invalidate()
    },
  })

  const revokeSessions = useMutation<RevokeSessionsResponse, Error, string>({
    mutationFn: (id) => revokePenggunaSessions(id),
    onSuccess: () => {
      void invalidate()
    },
  })

  return { resetPassword, setActive, revokeSessions }
}
