import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { applyApiFieldErrors } from '@/lib/form-errors'

import { createPengumuman, updatePengumuman, type Pengumuman, type PengumumanPayload } from '../api'
import {
  defaultPengumumanValues,
  pengumumanFormSchema,
  pengumumanToFormValues,
  type PengumumanFormValues,
} from '../schemas'
import { describePengumumanError } from '../utils'

const fields = ['judul', 'isi'] as const

function toPayload(values: PengumumanFormValues): PengumumanPayload {
  return {
    judul: values.judul.trim(),
    isi: values.isi.trim(),
  }
}

export function usePengumumanForm({
  pengumuman,
  onSuccess,
}: {
  pengumuman: Pengumuman | null
  onSuccess: () => void
}) {
  const queryClient = useQueryClient()
  const form = useForm<PengumumanFormValues>({
    resolver: zodResolver(pengumumanFormSchema),
    defaultValues: pengumuman ? pengumumanToFormValues(pengumuman) : defaultPengumumanValues,
  })

  const mutation = useMutation({
    mutationFn: (payload: PengumumanPayload) =>
      pengumuman ? updatePengumuman(pengumuman.id, payload) : createPengumuman(payload),
    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: ['pengumuman'] })
      form.reset(pengumumanToFormValues(saved))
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
      ? describePengumumanError(mutation.error, 'Pengumuman gagal disimpan. Coba lagi.')
      : null,
  }
}
