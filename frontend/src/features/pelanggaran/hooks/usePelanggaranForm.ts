import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { applyApiFieldErrors } from '@/lib/form-errors'

import {
  createPelanggaran,
  updatePelanggaran,
  type Pelanggaran,
  type PelanggaranPayload,
} from '../api'
import { PELANGGARAN_FORM_FIELDS } from '../constants'
import {
  defaultPelanggaranValues,
  pelanggaranFormSchema,
  pelanggaranToFormValues,
  type PelanggaranFormValues,
} from '../schemas'
import { describePelanggaranError } from '../utils'

function toPayload(values: PelanggaranFormValues): PelanggaranPayload {
  const sanksi = values.sanksi.trim()
  return {
    user_id: values.user_id.trim(),
    jenis: values.jenis.trim(),
    tanggal: values.tanggal.trim(),
    deskripsi: values.deskripsi.trim(),
    sanksi: sanksi || null,
  }
}

export function usePelanggaranForm({
  pelanggaran,
  onSuccess,
}: {
  pelanggaran: Pelanggaran | null
  onSuccess: (saved: Pelanggaran, mode: 'create' | 'edit') => void
}) {
  const queryClient = useQueryClient()
  const form = useForm<PelanggaranFormValues>({
    resolver: zodResolver(pelanggaranFormSchema),
    defaultValues: pelanggaran ? pelanggaranToFormValues(pelanggaran) : defaultPelanggaranValues,
  })

  const mutation = useMutation({
    mutationFn: (values: PelanggaranFormValues) => {
      const payload = toPayload(values)
      return pelanggaran ? updatePelanggaran(pelanggaran.id, payload) : createPelanggaran(payload)
    },
    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: ['pelanggaran'] })
      onSuccess(saved, pelanggaran ? 'edit' : 'create')
    },
    onError: () => {
      if (pelanggaran) {
        void queryClient.invalidateQueries({ queryKey: ['pelanggaran'] })
      }
    },
  })

  const submit = form.handleSubmit(async (values) => {
    try {
      await mutation.mutateAsync(values)
    } catch (error) {
      applyApiFieldErrors(error, form.setError, PELANGGARAN_FORM_FIELDS)
    }
  })

  return {
    form,
    submit,
    isSubmitting: mutation.isPending,
    error: mutation.error,
    errorMessage: mutation.error
      ? describePelanggaranError(mutation.error, 'Data pelanggaran gagal disimpan. Coba lagi.')
      : null,
  }
}
