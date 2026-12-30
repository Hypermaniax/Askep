import { RefreshCw } from 'lucide-react'

import { Button } from '@/components/ui/button'
import { FormField } from '@/components/ui/form-field'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'

import {
  AUDIT_AKSI_MAX_LENGTH,
  AUDIT_ENTITAS_MAX_LENGTH,
  AUDIT_UUID_MAX_LENGTH,
  type AuditFilterField,
} from '../constants'
import type { AuditFilterValues } from '../schemas'
import type { AuditFilterErrors } from '../utils'

type AuditAsramaOption = {
  id: string
  nama: string
}

type AuditFilterPanelProps = {
  values: AuditFilterValues
  errors: AuditFilterErrors
  hasActiveFilters: boolean
  canFilterAsrama: boolean
  asramas: ReadonlyArray<AuditAsramaOption>
  asramasLoading?: boolean
  onFieldChange: (field: AuditFilterField, value: string) => void
  onReset: () => void
}

export function AuditFilterPanel({
  values,
  errors,
  hasActiveFilters,
  canFilterAsrama,
  asramas,
  asramasLoading = false,
  onFieldChange,
  onReset,
}: AuditFilterPanelProps) {
  const errorId = (field: AuditFilterField) => (errors[field] ? `audit-${field}-error` : undefined)

  return (
    <section aria-labelledby="audit-filter-heading" className="flex flex-col gap-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-1">
          <h2 id="audit-filter-heading" className="text-sm font-semibold">
            Filter audit
          </h2>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Saring riwayat berdasarkan tanggal, aktor, aksi, entitas, atau asrama. Filter tersimpan
            di URL sehingga bisa di-refresh dan dibagikan.
          </p>
        </div>
        {hasActiveFilters ? (
          <Button type="button" variant="outline" size="sm" onClick={onReset}>
            <RefreshCw aria-hidden="true" />
            Reset filter
          </Button>
        ) : null}
      </div>

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        <FormField
          id="audit-from"
          label="Dari tanggal"
          error={errors.from}
          hint="Kosongkan untuk tanpa batas awal."
        >
          <Input
            id="audit-from"
            type="date"
            value={values.from}
            aria-invalid={Boolean(errors.from)}
            aria-describedby={errorId('from')}
            onChange={(event) => onFieldChange('from', event.target.value)}
          />
        </FormField>

        <FormField
          id="audit-to"
          label="Sampai tanggal"
          error={errors.to}
          hint="Kosongkan untuk tanpa batas akhir."
        >
          <Input
            id="audit-to"
            type="date"
            value={values.to}
            aria-invalid={Boolean(errors.to)}
            aria-describedby={errorId('to')}
            onChange={(event) => onFieldChange('to', event.target.value)}
          />
        </FormField>

        <FormField
          id="audit-user_id"
          label="Aktor (UUID pengguna)"
          error={errors.user_id}
          hint="Masukkan UUID pengguna untuk menyaring satu aktor."
        >
          <Input
            id="audit-user_id"
            type="text"
            value={values.user_id}
            maxLength={AUDIT_UUID_MAX_LENGTH}
            autoComplete="off"
            spellCheck={false}
            placeholder="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
            aria-invalid={Boolean(errors.user_id)}
            aria-describedby={errorId('user_id')}
            onChange={(event) => onFieldChange('user_id', event.target.value)}
          />
        </FormField>

        <FormField
          id="audit-aksi"
          label="Aksi"
          error={errors.aksi}
          hint="Cocok persis, misalnya warga.import atau kamar.pindah."
        >
          <Input
            id="audit-aksi"
            type="text"
            value={values.aksi}
            maxLength={AUDIT_AKSI_MAX_LENGTH}
            autoComplete="off"
            spellCheck={false}
            placeholder="mis. warga.import"
            aria-invalid={Boolean(errors.aksi)}
            aria-describedby={errorId('aksi')}
            onChange={(event) => onFieldChange('aksi', event.target.value)}
          />
        </FormField>

        <FormField
          id="audit-entitas"
          label="Entitas"
          error={errors.entitas}
          hint="Cocok persis, misalnya warga, kamar, atau pembayaran."
        >
          <Input
            id="audit-entitas"
            type="text"
            value={values.entitas}
            maxLength={AUDIT_ENTITAS_MAX_LENGTH}
            autoComplete="off"
            spellCheck={false}
            placeholder="mis. warga"
            aria-invalid={Boolean(errors.entitas)}
            aria-describedby={errorId('entitas')}
            onChange={(event) => onFieldChange('entitas', event.target.value)}
          />
        </FormField>

        {canFilterAsrama ? (
          <FormField
            id="audit-asrama_id"
            label="Filter asrama"
            error={errors.asrama_id}
            hint="Kosongkan untuk mengikuti asrama aktif di header atau semua asrama saat mode Semua Asrama."
          >
            <NativeSelect
              id="audit-asrama_id"
              value={values.asrama_id}
              disabled={asramasLoading}
              aria-invalid={Boolean(errors.asrama_id)}
              aria-describedby={errorId('asrama_id')}
              onChange={(event) => onFieldChange('asrama_id', event.target.value)}
            >
              <NativeSelectOption value="">Semua asrama</NativeSelectOption>
              {asramas.map((asrama) => (
                <NativeSelectOption key={asrama.id} value={asrama.id}>
                  {asrama.nama}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          </FormField>
        ) : null}
      </div>
    </section>
  )
}
