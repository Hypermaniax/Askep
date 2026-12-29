import { zodResolver } from '@hookform/resolvers/zod'
import { Trash2, UserPlus } from 'lucide-react'
import { useState } from 'react'
import { useForm } from 'react-hook-form'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty'
import { FormField } from '@/components/ui/form-field'
import { Input } from '@/components/ui/input'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { describeApiError } from '@/lib/api-errors'
import { applyApiFieldErrors } from '@/lib/form-errors'
import { formatTanggal } from '@/lib/format'

import type { Role, RoleMember } from '../api'
import { useRoleActions } from '../hooks/useRoleActions'
import { useRoleMembers } from '../hooks/useRoleMembers'
import { memberFormSchema, type MemberFormValues } from '../schemas'

type RoleMembersDialogProps = {
  role: Role
  open: boolean
  onOpenChange: (open: boolean) => void
  canManage: boolean
}

export function RoleMembersDialog({ role, open, onOpenChange, canManage }: RoleMembersDialogProps) {
  const query = useRoleMembers(role.id, open)
  const { assignMember, removeMember } = useRoleActions()
  const [removingId, setRemovingId] = useState<string | null>(null)
  const readOnly = !canManage || role.is_locked

  const form = useForm<MemberFormValues>({
    resolver: zodResolver(memberFormSchema),
    defaultValues: { user_id: '' },
  })
  const {
    register,
    handleSubmit,
    reset,
    setError,
    formState: { errors },
  } = form

  const submit = handleSubmit(async (values) => {
    try {
      await assignMember.mutateAsync({ roleId: role.id, userId: values.user_id.trim() })
      reset({ user_id: '' })
    } catch (error) {
      applyApiFieldErrors(error, setError, ['user_id'])
      return
    }
  })

  async function confirmRemove(member: RoleMember) {
    try {
      await removeMember.mutateAsync({ roleId: role.id, userId: member.user_id })
      setRemovingId(null)
    } catch {
      return
    }
  }

  const assignError = assignMember.error
    ? describeApiError(assignMember.error, 'Anggota gagal ditambahkan. Coba lagi.')
    : null
  const removeError = removeMember.error
    ? describeApiError(removeMember.error, 'Anggota gagal dihapus. Coba lagi.')
    : null
  const members = query.data ?? []

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => (!assignMember.isPending ? onOpenChange(next) : undefined)}
    >
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Anggota — {role.nama}</DialogTitle>
          <DialogDescription>
            Satu pengguna hanya memiliki satu role per asrama. Menambahkan pengguna yang sudah
            terdaftar di asrama ini akan memindahkan role-nya ke role ini.
          </DialogDescription>
        </DialogHeader>

        {readOnly ? (
          <Alert>
            <AlertTitle>Mode baca</AlertTitle>
            <AlertDescription>
              {role.is_locked
                ? 'Role sistem terkunci dan tidak dapat diubah.'
                : 'Anda hanya dapat melihat anggota role ini.'}
            </AlertDescription>
          </Alert>
        ) : null}

        {!readOnly ? (
          <form
            noValidate
            onSubmit={submit}
            className="flex flex-col gap-3 rounded-base border-2 border-border bg-background p-3"
          >
            <FormField
              id="member-user-id"
              label="ID pengguna (UUID)"
              error={errors.user_id?.message}
              hint="Tempel ID pengguna yang sudah terdaftar untuk diberi role ini."
            >
              <div className="flex flex-col gap-2 sm:flex-row">
                <Input
                  id="member-user-id"
                  placeholder="00000000-0000-0000-0000-000000000000"
                  aria-invalid={Boolean(errors.user_id)}
                  {...register('user_id')}
                />
                <Button type="submit" disabled={assignMember.isPending}>
                  <UserPlus aria-hidden="true" />
                  {assignMember.isPending ? 'Menambahkan…' : 'Tambah anggota'}
                </Button>
              </div>
            </FormField>
            {assignMember.isSuccess ? (
              <Alert>
                <AlertTitle>Anggota ditambahkan</AlertTitle>
                <AlertDescription>Daftar anggota role sudah diperbarui.</AlertDescription>
              </Alert>
            ) : null}
            {assignError ? (
              <Alert variant="destructive">
                <AlertTitle>Gagal menambahkan anggota</AlertTitle>
                <AlertDescription>{assignError}</AlertDescription>
              </Alert>
            ) : null}
          </form>
        ) : null}

        {removeError ? (
          <Alert variant="destructive">
            <AlertTitle>Gagal menghapus anggota</AlertTitle>
            <AlertDescription>{removeError}</AlertDescription>
          </Alert>
        ) : null}

        {query.isLoading ? (
          <LoadingState label="Memuat anggota…" />
        ) : query.error ? (
          <QueryErrorState error={query.error} onRetry={() => void query.refetch()} />
        ) : members.length === 0 ? (
          <Empty>
            <EmptyHeader>
              <EmptyTitle>Belum ada anggota</EmptyTitle>
              <EmptyDescription>Belum ada pengguna yang memakai role ini.</EmptyDescription>
            </EmptyHeader>
          </Empty>
        ) : (
          <div className="overflow-hidden rounded-base border-2 border-border bg-card">
            <Table>
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead>Pengguna</TableHead>
                  <TableHead>Sejak</TableHead>
                  {!readOnly ? <TableHead>Aksi</TableHead> : null}
                </TableRow>
              </TableHeader>
              <TableBody>
                {members.map((member) => (
                  <TableRow key={member.id}>
                    <TableCell>
                      <div className="flex flex-col gap-1">
                        <span className="font-medium">{member.nama}</span>
                        <span className="text-xs text-muted-foreground">{member.email}</span>
                      </div>
                    </TableCell>
                    <TableCell>{formatTanggal(member.created_at)}</TableCell>
                    {!readOnly ? (
                      <TableCell>
                        {removingId === member.user_id ? (
                          <div className="flex flex-wrap items-center gap-2">
                            <Button
                              type="button"
                              variant="destructive"
                              size="xs"
                              onClick={() => void confirmRemove(member)}
                              disabled={removeMember.isPending}
                            >
                              {removeMember.isPending ? 'Menghapus…' : 'Ya, hapus'}
                            </Button>
                            <Button
                              type="button"
                              variant="outline"
                              size="xs"
                              onClick={() => {
                                setRemovingId(null)
                                removeMember.reset()
                              }}
                              disabled={removeMember.isPending}
                            >
                              Batal
                            </Button>
                          </div>
                        ) : (
                          <Button
                            type="button"
                            variant="destructive"
                            size="xs"
                            onClick={() => setRemovingId(member.user_id)}
                            aria-label={`Hapus anggota ${member.nama}`}
                          >
                            <Trash2 aria-hidden="true" />
                            Hapus
                          </Button>
                        )}
                      </TableCell>
                    ) : null}
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        )}

        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            Tutup
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
