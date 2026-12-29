import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { updateMe, type UpdateProfilePayload, type User } from '../api'
import { applyApiFieldErrors, getApiErrorMessage } from '../errors'
import { authKeys } from '../query-keys'
import { profileSchema, type ProfileValues } from '../schemas'

const fields = ['nama', 'no_hp', 'jenis_kelamin', 'asal_daerah', 'status_pelajar'] as const

function toPayload(values: ProfileValues): UpdateProfilePayload {
  return {
    nama: values.nama.trim(),
    no_hp: values.no_hp.trim(),
    jenis_kelamin: values.jenis_kelamin || undefined,
    asal_daerah: values.asal_daerah.trim(),
    status_pelajar: values.status_pelajar || undefined,
  }
}

function toDefaults(user: User): ProfileValues {
  return {
    nama: user.nama,
    no_hp: user.no_hp,
    jenis_kelamin:
      user.jenis_kelamin === 'L' || user.jenis_kelamin === 'P' ? user.jenis_kelamin : '',
    asal_daerah: user.asal_daerah,
    status_pelajar:
      user.status_pelajar === 'pelajar' ||
      user.status_pelajar === 'mahasiswa' ||
      user.status_pelajar === 'lainnya'
        ? user.status_pelajar
        : '',
  }
}

export function useProfileForm(user: User) {
  const queryClient = useQueryClient()
  const form = useForm<ProfileValues>({
    resolver: zodResolver(profileSchema),
    defaultValues: toDefaults(user),
  })

  const mutation = useMutation({
    mutationFn: (payload: UpdateProfilePayload) => updateMe(payload),
    onSuccess: (updated) => {
      queryClient.setQueryData(authKeys.me(), updated)
      form.reset(toDefaults(updated))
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
    isSuccess: mutation.isSuccess,
    errorMessage: getApiErrorMessage(mutation.error, 'Profil gagal disimpan. Coba lagi.'),
  }
}
