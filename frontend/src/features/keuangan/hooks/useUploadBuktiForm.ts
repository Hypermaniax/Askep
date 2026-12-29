import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'

import { defaultUploadBuktiValues, uploadBuktiSchema, type UploadBuktiValues } from '../schemas'
import { describeKeuanganError, extractKeuanganFieldErrors } from '../utils'
import { useKeuanganActions } from './useKeuanganActions'

export function useUploadBuktiForm({
  tagihanId,
  onSuccess,
}: {
  tagihanId: string
  onSuccess?: () => void
}) {
  const { upload } = useKeuanganActions()
  const form = useForm<UploadBuktiValues>({
    resolver: zodResolver(uploadBuktiSchema),
    defaultValues: defaultUploadBuktiValues,
  })

  const submit = form.handleSubmit(async (values) => {
    if (!(values.file instanceof File)) return
    try {
      await upload.mutateAsync({
        tagihanId,
        payload: { file: values.file, catatan: values.catatan.trim() },
      })
      form.reset(defaultUploadBuktiValues)
      onSuccess?.()
    } catch (error) {
      const fields = extractKeuanganFieldErrors(error)
      for (const [field, message] of Object.entries(fields)) {
        if (field === 'file' || field === 'catatan') {
          form.setError(field, { type: 'server', message })
        }
      }
    }
  })

  return {
    form,
    submit,
    isSubmitting: upload.isPending,
    error: upload.error,
    errorMessage: upload.error
      ? describeKeuanganError(upload.error, 'Bukti pembayaran gagal diunggah. Coba lagi.', 'upload')
      : null,
  }
}
