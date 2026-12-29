import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { registerAccount, type RegisterPayload, type User } from '../api'
import { applyApiFieldErrors, getApiErrorMessage } from '../errors'
import { registerSchema, type RegisterValues } from '../schemas'

type Options = {
  onSuccess?: (user: User) => void
}

const fields = [
  'nama',
  'email',
  'password',
  'no_hp',
  'jenis_kelamin',
  'asal_daerah',
  'status_pelajar',
] as const

function toPayload(values: RegisterValues): RegisterPayload {
  const payload: RegisterPayload = {
    nama: values.nama.trim(),
    email: values.email.trim(),
    password: values.password,
  }
  if (values.no_hp.trim()) payload.no_hp = values.no_hp.trim()
  if (values.jenis_kelamin) payload.jenis_kelamin = values.jenis_kelamin
  if (values.asal_daerah.trim()) payload.asal_daerah = values.asal_daerah.trim()
  if (values.status_pelajar) payload.status_pelajar = values.status_pelajar
  return payload
}

export function useRegisterForm({ onSuccess }: Options = {}) {
  const form = useForm<RegisterValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      nama: '',
      email: '',
      password: '',
      no_hp: '',
      jenis_kelamin: '',
      asal_daerah: '',
      status_pelajar: '',
    },
  })

  const mutation = useMutation({
    mutationFn: (payload: RegisterPayload) => registerAccount(payload),
    onSuccess: (user) => {
      onSuccess?.(user)
    },
  })

  const submit = form.handleSubmit(async (values) => {
    try {
      await mutation.mutateAsync(toPayload(values))
    } catch (error) {
      applyApiFieldErrors(error, form.setError, fields)
    }
  })

  return {
    form,
    submit,
    isSubmitting: mutation.isPending,
    errorMessage: getApiErrorMessage(mutation.error, 'Pendaftaran gagal. Coba lagi.'),
  }
}
