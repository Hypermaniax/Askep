import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useForm } from 'react-hook-form'

import { ApiError } from '@/lib/api-client'
import { describeApiError } from '@/lib/api-errors'

import { createPengguna, type CreatePenggunaResponse } from '../api'
import { penggunaKeys } from '../query-keys'
import {
  createPenggunaSchema,
  defaultCreatePenggunaValues,
  type CreatePenggunaValues,
} from '../schemas'
import { getCreatePenggunaServerErrors, toCreatePenggunaPayload } from '../utils'

type Options = {
  onSuccess: (created: CreatePenggunaResponse) => void
}

export function usePenggunaForm({ onSuccess }: Options) {
  const queryClient = useQueryClient()
  const form = useForm<CreatePenggunaValues>({
    resolver: zodResolver(createPenggunaSchema),
    defaultValues: defaultCreatePenggunaValues,
  })
  const [formError, setFormError] = useState<string | null>(null)

  const mutation = useMutation({
    mutationFn: createPengguna,
  })

  const submit = form.handleSubmit(async (values) => {
    setFormError(null)
    form.clearErrors()
    try {
      const created = await mutation.mutateAsync(toCreatePenggunaPayload(values))
      mutation.reset()
      void queryClient.invalidateQueries({ queryKey: penggunaKeys.all })
      onSuccess(created)
    } catch (error) {
      if (error instanceof ApiError) {
        if (error.status === 422) {
          const fieldErrors = getCreatePenggunaServerErrors(error)
          let mapped = false
          for (const [field, message] of Object.entries(fieldErrors)) {
            form.setError(field as keyof CreatePenggunaValues, {
              type: 'server',
              message,
            })
            mapped = true
          }
          if (!mapped) {
            setFormError(error.message || 'Periksa kembali data yang dikirim.')
          }
          return
        }
        if (error.status === 409) {
          form.setError('email', {
            type: 'server',
            message: error.message || 'Email sudah terdaftar.',
          })
          return
        }
        setFormError(describeApiError(error, 'Pengguna gagal dibuat. Coba lagi.'))
        return
      }
      setFormError('Pengguna gagal dibuat. Coba lagi.')
    }
  })

  return {
    form,
    submit,
    isSubmitting: mutation.isPending,
    formError,
  }
}
