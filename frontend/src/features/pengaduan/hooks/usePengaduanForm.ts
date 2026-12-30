import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { applyApiFieldErrors } from '@/lib/form-errors'

import {
  createPengaduan,
  updatePengaduan,
  uploadPengaduanFoto,
  type Pengaduan,
  type PengaduanPayload,
} from '../api'
import { PENGADUAN_FORM_FIELDS } from '../constants'
import {
  defaultPengaduanValues,
  pengaduanFormSchema,
  pengaduanToFormValues,
  type PengaduanFormValues,
} from '../schemas'
import { describePengaduanError } from '../utils'

function toPayload(values: PengaduanFormValues): PengaduanPayload {
  return {
    judul: values.judul.trim(),
    kategori: values.kategori.trim(),
    deskripsi: values.deskripsi.trim(),
    kamar_id: values.kamar_id.trim() || null,
  }
}

export function usePengaduanForm({
  pengaduan,
  onSuccess,
}: {
  pengaduan: Pengaduan | null
  onSuccess: (saved: Pengaduan, mode: 'create' | 'edit') => void
}) {
  const queryClient = useQueryClient()
  const form = useForm<PengaduanFormValues>({
    resolver: zodResolver(pengaduanFormSchema),
    defaultValues: pengaduan ? pengaduanToFormValues(pengaduan) : defaultPengaduanValues,
  })

  const mutation = useMutation({
    mutationFn: async (values: PengaduanFormValues) => {
      const payload = toPayload(values)
      const foto = values.foto instanceof File ? values.foto : null
      if (pengaduan) {
        const updated = await updatePengaduan(pengaduan.id, payload)
        if (foto) {
          return uploadPengaduanFoto(pengaduan.id, foto)
        }
        return updated
      }
      return createPengaduan(payload, foto)
    },
    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: ['pengaduan'] })
      onSuccess(saved, pengaduan ? 'edit' : 'create')
    },
    onError: () => {
      if (pengaduan) {
        void queryClient.invalidateQueries({ queryKey: ['pengaduan'] })
      }
    },
  })

  const submit = form.handleSubmit(async (values) => {
    try {
      await mutation.mutateAsync(values)
    } catch (error) {
      applyApiFieldErrors(error, form.setError, PENGADUAN_FORM_FIELDS)
    }
  })

  return {
    form,
    submit,
    isSubmitting: mutation.isPending,
    error: mutation.error,
    errorMessage: mutation.error
      ? describePengaduanError(mutation.error, 'Data pengaduan gagal disimpan. Coba lagi.')
      : null,
  }
}
