import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { AUTH_SESSION_ESTABLISHED_EVENT } from '@/lib/api-client'
import { login, type LoginPayload, type User } from '../api'
import { applyApiFieldErrors, getApiErrorMessage } from '../errors'
import { authKeys } from '../query-keys'
import { loginSchema, type LoginValues } from '../schemas'

type Options = {
  initialEmail?: string
  onSuccess?: (user: User) => void
}

export function useLoginForm({ initialEmail = '', onSuccess }: Options = {}) {
  const queryClient = useQueryClient()
  const form = useForm<LoginValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: initialEmail, password: '' },
  })

  const mutation = useMutation({
    mutationFn: (values: LoginPayload) => login(values),
    onSuccess: (user) => {
      queryClient.setQueryData(authKeys.me(), user)
      window.dispatchEvent(new Event(AUTH_SESSION_ESTABLISHED_EVENT))
      void queryClient.invalidateQueries({ queryKey: authKeys.asramas() })
      void queryClient.invalidateQueries({ queryKey: authKeys.menusRoot() })
      onSuccess?.(user)
    },
  })

  const submit = form.handleSubmit(async (values) => {
    try {
      await mutation.mutateAsync(values)
    } catch (error) {
      applyApiFieldErrors(error, form.setError, ['email', 'password'])
    }
  })

  return {
    form,
    submit,
    isSubmitting: mutation.isPending,
    errorMessage: getApiErrorMessage(
      mutation.error,
      'Tidak dapat masuk. Coba lagi.',
      'Email atau password salah.',
    ),
  }
}
