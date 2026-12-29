import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { describeApiError } from '@/lib/api-errors'
import { applyApiFieldErrors } from '@/lib/form-errors'

import { createInventaris, updateInventaris, type Inventaris, type InventarisPayload } from '../api'
import {
  defaultInventarisValues,
  inventarisFormSchema,
  inventarisToFormValues,
  type InventarisFormValues,
} from '../schemas'

const fields = ['kamar_id', 'nama', 'kategori', 'jumlah', 'kondisi', 'catatan'] as const

function toPayload(values: InventarisFormValues): InventarisPayload {
  return {
    kamar_id: values.lokasi === 'kamar' ? values.kamar_id.trim() : null,
    nama: values.nama.trim(),
    kategori: values.kategori.trim(),
    jumlah: values.jumlah,
    kondisi: values.kondisi,
    catatan: values.catatan.trim(),
  }
}

export function useInventarisForm({
  inventaris,
  onSuccess,
}: {
  inventaris: Inventaris | null
  onSuccess: () => void
}) {
  const queryClient = useQueryClient()
  const form = useForm<InventarisFormValues>({
    resolver: zodResolver(inventarisFormSchema),
    defaultValues: inventaris ? inventarisToFormValues(inventaris) : defaultInventarisValues,
  })

  const mutation = useMutation({
    mutationFn: (payload: InventarisPayload) =>
      inventaris ? updateInventaris(inventaris.id, payload) : createInventaris(payload),
    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: ['inventaris'] })
      form.reset(inventarisToFormValues(saved))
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
      ? describeApiError(mutation.error, 'Data inventaris gagal disimpan. Coba lagi.')
      : null,
  }
}
