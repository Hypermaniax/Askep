import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { applyApiFieldErrors } from '@/lib/form-errors'
import { describeApiError } from '@/lib/api-errors'

import { createKamar, updateKamar, type Kamar, type KamarPayload } from '../api'
import {
  defaultKamarValues,
  kamarFormSchema,
  kamarToFormValues,
  type KamarFormValues,
} from '../schemas'

const fields = ['kode', 'kapasitas', 'keterangan', 'is_active'] as const

export function useKamarForm({ kamar, onSuccess }: { kamar: Kamar | null; onSuccess: () => void }) {
  const queryClient = useQueryClient()
  const form = useForm<KamarFormValues>({
    resolver: zodResolver(kamarFormSchema),
    defaultValues: kamar ? kamarToFormValues(kamar) : defaultKamarValues,
  })

  const mutation = useMutation({
    mutationFn: (payload: KamarPayload) =>
      kamar ? updateKamar(kamar.id, payload) : createKamar(payload),
    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: ['kamar'] })
      void queryClient.invalidateQueries({ queryKey: ['warga'] })
      form.reset(kamarToFormValues(saved))
      onSuccess()
    },
  })

  const submit = form.handleSubmit(async (values) => {
    try {
      await mutation.mutateAsync({
        kode: values.kode.trim(),
        kapasitas: values.kapasitas,
        keterangan: values.keterangan.trim(),
        is_active: values.is_active,
      })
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
      ? describeApiError(mutation.error, 'Data kamar gagal disimpan. Coba lagi.')
      : null,
  }
}
