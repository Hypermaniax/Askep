import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { clearAuthClientState } from '@/lib/auth-storage'
import { changePassword, type ChangePasswordPayload } from '../api'
import { applyApiFieldErrors, getApiErrorMessage } from '../errors'
import { changePasswordSchema, type ChangePasswordValues } from '../schemas'

type Options = {
  onSuccess?: () => void
}

export function useChangePasswordForm({ onSuccess }: Options = {}) {
  const queryClient = useQueryClient()
  const form = useForm<ChangePasswordValues>({
    resolver: zodResolver(changePasswordSchema),
    defaultValues: { current_password: '', new_password: '', confirm_password: '' },
  })

  const mutation = useMutation({
    mutationFn: (payload: ChangePasswordPayload) => changePassword(payload),
    onSuccess: () => {
      onSuccess?.()
      clearAuthClientState(queryClient)
    },
  })

  const submit = form.handleSubmit(async (values) => {
    try {
      await mutation.mutateAsync({
        current_password: values.current_password,
        new_password: values.new_password,
      })
    } catch (error) {
      applyApiFieldErrors(error, form.setError, [
        'current_password',
        'new_password',
        'confirm_password',
      ])
    }
  })

  return {
    form,
    submit,
    isSubmitting: mutation.isPending,
    errorMessage: getApiErrorMessage(mutation.error, 'Password gagal diubah. Coba lagi.'),
  }
}
