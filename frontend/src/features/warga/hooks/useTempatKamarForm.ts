import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'

import { useWargaActions } from './useWargaActions'
import { tempatKamarSchema, type TempatKamarValues } from '../schemas'
import { describeWargaError, extractWargaFieldErrors } from '../utils'

export function useTempatKamarForm({
  wargaId,
  onSuccess,
}: {
  wargaId: string
  onSuccess?: () => void
}) {
  const { checkIn } = useWargaActions()
  const form = useForm<TempatKamarValues>({
    resolver: zodResolver(tempatKamarSchema),
    defaultValues: { kamar_id: '' },
  })

  const submit = form.handleSubmit(async (values) => {
    try {
      await checkIn.mutateAsync({ id: wargaId, kamarId: values.kamar_id })
      form.reset()
      onSuccess?.()
    } catch (error) {
      const fields = extractWargaFieldErrors(error)
      for (const [field, message] of Object.entries(fields)) {
        if (field === 'kamar_id') {
          form.setError('kamar_id', { type: 'server', message })
        }
      }
    }
  })

  return {
    form,
    submit,
    isSubmitting: checkIn.isPending,
    error: checkIn.error,
    errorMessage: checkIn.error
      ? describeWargaError(
          checkIn.error,
          'Warga gagal ditempatkan di kamar. Coba lagi.',
          'check-in',
        )
      : null,
  }
}
