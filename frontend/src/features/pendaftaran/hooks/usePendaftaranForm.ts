import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { ApiError } from '@/lib/api-client'
import { describeApiError } from '@/lib/api-errors'

import {
  submitPendaftaran,
  type AsramaOption,
  type Pendaftaran,
  type SubmitPendaftaranPayload,
} from '../api'
import { labelDokumen } from '../constants'
import { pendaftaranKeys } from '../query-keys'
import {
  defaultPendaftaranValues,
  pendaftaranFormSchema,
  type PendaftaranFormValues,
} from '../schemas'
import { collectDokumenUploads, extractFieldErrors } from '../utils'

const PROFILE_FIELDS = ['jenis_kelamin', 'asal_daerah', 'status_pelajar', 'user'] as const
const FORM_FIELDS = ['asrama_id', 'alamat', 'catatan'] as const

type Options = {
  asramas: AsramaOption[]
  onSuccess?: (item: Pendaftaran) => void
}

function isProfileField(field: string): boolean {
  return (PROFILE_FIELDS as readonly string[]).includes(field)
}

export function usePendaftaranForm({ asramas, onSuccess }: Options) {
  const queryClient = useQueryClient()
  const form = useForm<PendaftaranFormValues>({
    resolver: zodResolver(pendaftaranFormSchema),
    defaultValues: defaultPendaftaranValues,
  })

  const mutation = useMutation({
    mutationFn: (payload: SubmitPendaftaranPayload) => submitPendaftaran(payload),
    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: pendaftaranKeys.all })
      form.reset(defaultPendaftaranValues)
      onSuccess?.(saved)
    },
  })

  const submit = form.handleSubmit(async (values) => {
    const selected = asramas.find((item) => item.id === values.asrama_id && item.pendaftaran_dibuka)
    if (!selected) {
      form.setError('asrama_id', {
        type: 'server',
        message: 'Asrama tujuan tidak tersedia atau pendaftaran ditutup.',
      })
      return
    }

    let missingDocument = false
    for (const jenis of selected.dokumen_wajib) {
      if (!values.dokumen[jenis]) {
        form.setError(`dokumen.${jenis}`, {
          type: 'server',
          message: `Dokumen ${labelDokumen(jenis)} wajib diunggah.`,
        })
        missingDocument = true
      }
    }
    if (missingDocument) return

    const dokumen = collectDokumenUploads(values.dokumen, selected.dokumen_wajib)

    try {
      await mutation.mutateAsync({
        asrama_id: selected.id,
        alamat: values.alamat.trim(),
        catatan: values.catatan.trim(),
        dokumen,
      })
    } catch (error) {
      if (error instanceof ApiError && error.status === 422 && error.details?.length) {
        for (const detail of error.details) {
          if ((FORM_FIELDS as readonly string[]).includes(detail.field)) {
            form.setError(detail.field as (typeof FORM_FIELDS)[number], {
              type: 'server',
              message: detail.message,
            })
          } else if (detail.field.startsWith('dokumen_')) {
            const jenis = detail.field.slice('dokumen_'.length)
            form.setError(`dokumen.${jenis}`, { type: 'server', message: detail.message })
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
  const rootErrorMessage =
    mutation.error instanceof ApiError && mutation.error.status === 422
      ? Object.entries(fieldErrors)
          .filter(
            ([field]) =>
              !isProfileField(field) &&
              !(FORM_FIELDS as readonly string[]).includes(field) &&
              !field.startsWith('dokumen_'),
          )
          .map(([, message]) => message)
          .join(' ') || null
      : null

  const validationWithoutDetails =
    mutation.error instanceof ApiError &&
    mutation.error.status === 422 &&
    !mutation.error.details?.length
      ? mutation.error.message
      : null

  const errorMessage =
    mutation.error && !(mutation.error instanceof ApiError && mutation.error.status === 422)
      ? describeApiError(mutation.error, 'Pendaftaran gagal dikirim. Coba lagi.')
      : (rootErrorMessage ?? validationWithoutDetails)

  return {
    form,
    submit,
    isSubmitting: mutation.isPending,
    error: mutation.error,
    errorMessage,
    profileErrors,
  }
}
