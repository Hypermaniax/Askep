import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'

import { pindahKamarSchema, type PindahKamarValues } from '../schemas'
import { describeWargaError, extractWargaFieldErrors } from '../utils'
import { useWargaActions } from './useWargaActions'

export function usePindahKamarForm({
  wargaId,
  onSuccess,
}: {
  wargaId: string
  onSuccess?: () => void
}) {
  const { pindahKamar } = useWargaActions()
  const form = useForm<PindahKamarValues>({
    resolver: zodResolver(pindahKamarSchema),
    defaultValues: { kamar_tujuan_id: '', alasan: '' },
  })

  const submit = form.handleSubmit(async (values) => {
    try {
      await pindahKamar.mutateAsync({
        id: wargaId,
        kamarTujuanId: values.kamar_tujuan_id,
        alasan: values.alasan.trim(),
      })
      form.reset()
      onSuccess?.()
    } catch (error) {
      const fields = extractWargaFieldErrors(error)
      for (const [field, message] of Object.entries(fields)) {
        if (field === 'kamar_tujuan_id' || field === 'alasan') {
          form.setError(field, { type: 'server', message })
        }
      }
    }
  })

  return {
    form,
    submit,
    isSubmitting: pindahKamar.isPending,
    error: pindahKamar.error,
    errorMessage: pindahKamar.error
      ? describeWargaError(pindahKamar.error, 'Kamar warga gagal dipindahkan. Coba lagi.', 'pindah')
      : null,
  }
}
