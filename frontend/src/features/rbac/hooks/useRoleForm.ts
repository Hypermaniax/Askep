import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useForm } from 'react-hook-form'

import { applyApiFieldErrors } from '@/lib/form-errors'

import { createRole, updateRole, type Role, type RolePayload } from '../api'
import {
  defaultRoleValues,
  roleFormSchema,
  roleToFormValues,
  type RoleFormValues,
} from '../schemas'

const fields = ['nama', 'slug', 'deskripsi'] as const

function toPayload(values: RoleFormValues): RolePayload {
  return {
    nama: values.nama.trim(),
    slug: values.slug.trim(),
    deskripsi: values.deskripsi.trim(),
  }
}

export function useRoleForm({
  asramaId,
  role,
  onSuccess,
}: {
  asramaId: string | null
  role: Role | null
  onSuccess: () => void
}) {
  const queryClient = useQueryClient()
  const form = useForm<RoleFormValues>({
    resolver: zodResolver(roleFormSchema),
    defaultValues: role ? roleToFormValues(role) : defaultRoleValues,
  })

  const mutation = useMutation({
    mutationFn: (payload: RolePayload) => {
      if (role) return updateRole(role.id, payload)
      return createRole(asramaId as string, payload)
    },
    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: ['rbac'] })
      void queryClient.invalidateQueries({ queryKey: ['auth', 'asramas'] })
      form.reset(roleToFormValues(saved))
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
  }
}
