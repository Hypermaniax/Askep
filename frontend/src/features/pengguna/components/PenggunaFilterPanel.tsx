import { RefreshCw } from 'lucide-react'

import { Button } from '@/components/ui/button'
import { FormField } from '@/components/ui/form-field'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'

import {
  PENGGUNA_Q_MAX_LENGTH,
  PENGGUNA_STATUS_OPTIONS,
  type PenggunaFilterField,
} from '../constants'
import type { PenggunaFilterValues } from '../schemas'
import type { PenggunaFilterErrors } from '../utils'

type PenggunaAsramaOption = {
  id: string
  nama: string
}

type PenggunaFilterPanelProps = {
  values: PenggunaFilterValues
  errors: PenggunaFilterErrors
  hasActiveFilters: boolean
  asramas: ReadonlyArray<PenggunaAsramaOption>
  asramasLoading?: boolean
  onFieldChange: (field: PenggunaFilterField, value: string) => void
  onReset: () => void
}

export function PenggunaFilterPanel({
  values,
  errors,
  hasActiveFilters,
  asramas,
  asramasLoading = false,
  onFieldChange,
  onReset,
}: PenggunaFilterPanelProps) {
  const errorId = (field: PenggunaFilterField) =>
    errors[field] ? `pengguna-${field}-error` : undefined

  return (
    <section aria-labelledby="pengguna-filter-heading" className="flex flex-col gap-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-1">
          <h2 id="pengguna-filter-heading" className="text-sm font-semibold">
            Filter pengguna
          </h2>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Cari berdasarkan nama atau email, saring status akun, atau tampilkan pengguna yang
            memiliki keanggotaan di asrama tertentu. Filter tersimpan di URL.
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
        <FormField id="pengguna-q" label="Cari pengguna" error={errors.q}>
          <Input
            id="pengguna-q"
            type="search"
            value={values.q}
            maxLength={PENGGUNA_Q_MAX_LENGTH}
            autoComplete="off"
            placeholder="Cari nama atau email"
            aria-invalid={Boolean(errors.q)}
            aria-describedby={errorId('q')}
            onChange={(event) => onFieldChange('q', event.target.value)}
          />
        </FormField>

        <FormField id="pengguna-status" label="Status akun" error={errors.status}>
          <NativeSelect
            id="pengguna-status"
            value={values.status}
            aria-invalid={Boolean(errors.status)}
            aria-describedby={errorId('status')}
            onChange={(event) => onFieldChange('status', event.target.value)}
          >
            {PENGGUNA_STATUS_OPTIONS.map((option) => (
              <NativeSelectOption key={option.value} value={option.value}>
                {option.label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </FormField>

        <FormField
          id="pengguna-asrama_id"
          label="Asrama keanggotaan"
          error={errors.asrama_id}
          hint="Hanya menampilkan pengguna dengan keanggotaan role di asrama tersebut."
        >
          <NativeSelect
            id="pengguna-asrama_id"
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
      </div>
    </section>
  )
}
