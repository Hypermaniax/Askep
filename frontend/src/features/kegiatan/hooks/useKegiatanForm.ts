import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useRef } from 'react'
import { useForm } from 'react-hook-form'

import { applyApiFieldErrors } from '@/lib/form-errors'

import {
  createKegiatan,
  updateKegiatan,
  uploadKegiatanCover,
  type Kegiatan,
  type KegiatanPayload,
} from '../api'
import {
  defaultKegiatanValues,
  kegiatanFormSchema,
  kegiatanToFormValues,
  type KegiatanFormValues,
} from '../schemas'
import { describeKegiatanError } from '../utils'

const fields = [
  'nama',
  'deskripsi',
  'tanggal',
  'waktu_mulai',
  'waktu_selesai',
  'lokasi',
  'tampil_di_publik',
] as const

function toPayload(values: KegiatanFormValues): KegiatanPayload {
  return {
    nama: values.nama.trim(),
    deskripsi: values.deskripsi.trim(),
    tanggal: values.tanggal.trim(),
    waktu_mulai: values.waktu_mulai.trim(),
    waktu_selesai: values.waktu_selesai.trim(),
    lokasi: values.lokasi.trim(),
    tampil_di_publik: values.tampil_di_publik,
  }
}

export function useKegiatanForm({
  kegiatan,
  onSuccess,
}: {
  kegiatan: Kegiatan | null
  onSuccess: () => void
}) {
  const queryClient = useQueryClient()
  const savedIdRef = useRef<string | null>(null)
  const form = useForm<KegiatanFormValues>({
    resolver: zodResolver(kegiatanFormSchema),
    defaultValues: kegiatan ? kegiatanToFormValues(kegiatan) : defaultKegiatanValues,
  })

  const mutation = useMutation({
    mutationFn: async (values: KegiatanFormValues) => {
      const payload = toPayload(values)
      let saved: Kegiatan
      if (kegiatan) {
        saved = await updateKegiatan(kegiatan.id, payload)
      } else if (savedIdRef.current) {
        saved = await updateKegiatan(savedIdRef.current, payload)
      } else {
        saved = await createKegiatan(payload)
        savedIdRef.current = saved.id
      }
      if (values.cover instanceof File) {
        saved = await uploadKegiatanCover(saved.id, values.cover)
      }
      return saved
    },
    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: ['kegiatan'] })
      form.reset(kegiatanToFormValues(saved))
      savedIdRef.current = null
      onSuccess()
    },
    onError: () => {
      if (savedIdRef.current) {
        void queryClient.invalidateQueries({ queryKey: ['kegiatan'] })
      }
    },
  })

  const submit = form.handleSubmit(async (values) => {
    try {
      await mutation.mutateAsync(values)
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
      ? describeKegiatanError(mutation.error, 'Data kegiatan gagal disimpan. Coba lagi.')
      : null,
  }
}
