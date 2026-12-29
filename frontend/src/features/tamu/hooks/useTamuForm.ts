import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { applyApiFieldErrors } from '@/lib/form-errors'

import { createTamu, type TamuPayload } from '../api'
import { defaultTamuValues, tamuFormSchema, type TamuFormValues } from '../schemas'
import { describeTamuError } from '../utils'

const fields = ['nama', 'no_hp', 'asal', 'tujuan', 'warga_id', 'catatan'] as const

function toPayload(values: TamuFormValues): TamuPayload {
  return {
    nama: values.nama.trim(),
    no_hp: values.no_hp.trim(),
    asal: values.asal.trim(),
    tujuan: values.tujuan.trim(),
    warga_id: values.warga_id || null,
    catatan: values.catatan.trim(),
  }
}

export function useTamuForm({ onSuccess }: { onSuccess: () => void }) {
  const queryClient = useQueryClient()
  const form = useForm<TamuFormValues>({
    resolver: zodResolver(tamuFormSchema),
    defaultValues: defaultTamuValues,
  })

  const mutation = useMutation({
    mutationFn: (payload: TamuPayload) => createTamu(payload),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ['tamu'] })
      form.reset(defaultTamuValues)
      onSuccess()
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
    error: mutation.error,
    errorMessage: mutation.error
      ? describeTamuError(mutation.error, 'Data tamu gagal disimpan. Coba lagi.')
      : null,
  }
}
