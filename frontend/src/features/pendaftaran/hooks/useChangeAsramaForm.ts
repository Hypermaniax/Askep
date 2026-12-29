import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { ApiError } from '@/lib/api-client'
import { describeApiError } from '@/lib/api-errors'

import { changePendaftaranAsrama, type Pendaftaran } from '../api'
import { pendaftaranKeys } from '../query-keys'
import { changeAsramaSchema, type ChangeAsramaValues } from '../schemas'
import { extractFieldErrors } from '../utils'

const PROFILE_FIELDS = ['jenis_kelamin', 'asal_daerah', 'status_pelajar', 'user'] as const

type Options = {
  initialAsramaId?: string
  onSuccess?: (item: Pendaftaran) => void
}

export function useChangeAsramaForm({ initialAsramaId = '', onSuccess }: Options = {}) {
  const queryClient = useQueryClient()
  const form = useForm<ChangeAsramaValues>({
    resolver: zodResolver(changeAsramaSchema),
    defaultValues: { asrama_id: initialAsramaId },
  })

  const mutation = useMutation({
    mutationFn: (asramaId: string) => changePendaftaranAsrama(asramaId),
    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: pendaftaranKeys.all })
      form.reset({ asrama_id: saved.asrama_id })
      onSuccess?.(saved)
    },
  })

  const submit = form.handleSubmit(async (values) => {
    try {
      await mutation.mutateAsync(values.asrama_id)
    } catch (error) {
      if (error instanceof ApiError && error.status === 422 && error.details) {
        for (const detail of error.details) {
          if (detail.field === 'asrama_id') {
            form.setError('asrama_id', { type: 'server', message: detail.message })
          }
        }
      }
    }
  })

  const fieldErrors = extractFieldErrors(mutation.error)
  const profileErrors: Record<string, string> = {}
  for (const field of PROFILE_FIELDS) {
    if (fieldErrors[field]) profileErrors[field] = fieldErrors[field]
  }

  const requirementErrors =
    mutation.error instanceof ApiError && mutation.error.status === 422
      ? Object.entries(fieldErrors)
          .filter(
            ([field]) =>
              field !== 'asrama_id' && !(PROFILE_FIELDS as readonly string[]).includes(field),
          )
          .map(([, message]) => message)
      : []

  const errorMessage =
    mutation.error && !(mutation.error instanceof ApiError && mutation.error.status === 422)
      ? describeApiError(mutation.error, 'Asrama tujuan gagal diubah. Coba lagi.')
      : null

  return {
    form,
    submit,
    isSubmitting: mutation.isPending,
    isSuccess: mutation.isSuccess,
    error: mutation.error,
    errorMessage,
    profileErrors,
    requirementErrors,
  }
}
