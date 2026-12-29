import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { ApiError } from '@/lib/api-client'
import { applyApiFieldErrors } from '@/lib/form-errors'

import { createAsrama, updateAsrama, type Asrama, type AsramaPayload } from '../api'
import {
  asramaFormSchema,
  asramaToFormValues,
  defaultAsramaValues,
  parseDokumenWajib,
  type AsramaFormValues,
} from '../schemas'

const fields = [
  'nama',
  'jenis',
  'alamat',
  'aturan_keanggotaan',
  'iuran_nominal',
  'periode_tagihan',
  'tanggal_jatuh_tempo',
  'syarat_asal_daerah',
  'wajib_status_pelajar',
  'dokumen_wajib',
  'pendaftaran_dibuka',
  'is_active',
] as const

function toPayload(values: AsramaFormValues): AsramaPayload {
  return {
    nama: values.nama.trim(),
    jenis: values.jenis,
    alamat: values.alamat.trim(),
    aturan_keanggotaan: values.aturan_keanggotaan.trim(),
    iuran_nominal: values.iuran_nominal,
    periode_tagihan: values.periode_tagihan,
    tanggal_jatuh_tempo: values.tanggal_jatuh_tempo,
    syarat_asal_daerah: values.syarat_asal_daerah.trim() || null,
    wajib_status_pelajar: values.wajib_status_pelajar,
    dokumen_wajib: parseDokumenWajib(values.dokumen_wajib_text),
    pendaftaran_dibuka: values.pendaftaran_dibuka,
    is_active: values.is_active,
  }
}

export function useAsramaForm({
  asrama,
  onSuccess,
}: {
  asrama: Asrama | null
  onSuccess: () => void
}) {
  const queryClient = useQueryClient()
  const form = useForm<AsramaFormValues>({
    resolver: zodResolver(asramaFormSchema),
    defaultValues: asrama ? asramaToFormValues(asrama) : defaultAsramaValues,
  })

  const mutation = useMutation({
    mutationFn: (payload: AsramaPayload) =>
      asrama ? updateAsrama(asrama.id, payload) : createAsrama(payload),
    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: ['asrama'] })
      void queryClient.invalidateQueries({ queryKey: ['auth'] })
      form.reset(asramaToFormValues(saved))
      onSuccess()
    },
  })

  const submit = form.handleSubmit(async (values) => {
    try {
      await mutation.mutateAsync(toPayload(values))
    } catch (error) {
      let mappedDokumen = false
      if (error instanceof ApiError && error.status === 422 && error.details) {
        const detail = error.details.find((item) => item.field.startsWith('dokumen_wajib'))
        if (detail) {
          form.setError('dokumen_wajib_text', { type: 'server', message: detail.message })
          mappedDokumen = true
        }
      }
      if (!mappedDokumen) {
        applyApiFieldErrors(error, form.setError, fields)
      }
    }
  })

  return {
    form,
    submit,
    isSubmitting: mutation.isPending,
    error: mutation.error,
  }
}
