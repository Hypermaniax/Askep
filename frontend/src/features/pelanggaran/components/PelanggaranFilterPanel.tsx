import { RefreshCw } from 'lucide-react'

import { Button } from '@/components/ui/button'
import { FormField } from '@/components/ui/form-field'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'

import type { PelanggaranWargaOption } from '../api'
import {
  PELANGGARAN_JENIS_MAX,
  PELANGGARAN_SEARCH_MAX,
  type PelanggaranFilterField,
} from '../constants'
import type { PelanggaranFilterValues } from '../schemas'
import { formatWargaOptionLabel, type PelanggaranFilterErrors } from '../utils'

type PelanggaranFilterPanelProps = {
  values: PelanggaranFilterValues
  errors: PelanggaranFilterErrors
  hasActiveFilters: boolean
  showWarga?: boolean
  description?: string
  wargaOptions?: PelanggaranWargaOption[]
  wargaLoading?: boolean
  wargaError?: unknown
  wargaDisabled?: boolean
  onRetryWarga?: () => void
  onFieldChange: (field: PelanggaranFilterField, value: string) => void
  onReset: () => void
}

export function PelanggaranFilterPanel({
  values,
  errors,
  hasActiveFilters,
  showWarga = true,
  description = 'Saring pelanggaran berdasarkan warga, tanggal, atau jenis. Filter tersimpan di URL.',
  wargaOptions = [],
  wargaLoading = false,
  wargaError = null,
  wargaDisabled = false,
  onRetryWarga,
  onFieldChange,
  onReset,
}: PelanggaranFilterPanelProps) {
  const errorId = (field: PelanggaranFilterField) =>
    errors[field] ? `pelanggaran-${field}-error` : undefined
  const wargaUnavailable = wargaDisabled || Boolean(wargaError)
  const hasSelectedWargaOption = wargaOptions.some((option) => option.user_id === values.user_id)

  return (
    <section aria-labelledby="pelanggaran-filter-heading" className="flex flex-col gap-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-1">
          <h2 id="pelanggaran-filter-heading" className="text-sm font-semibold">
            Filter pelanggaran
          </h2>
          <p className="max-w-2xl text-sm text-muted-foreground">{description}</p>
        </div>
        {hasActiveFilters ? (
          <Button type="button" variant="outline" size="sm" onClick={onReset}>
            <RefreshCw aria-hidden="true" />
            Reset filter
          </Button>
        ) : null}
      </div>

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        <FormField id="pelanggaran-q" label="Cari" error={errors.q}>
          <Input
            id="pelanggaran-q"
            type="search"
            value={values.q}
            maxLength={PELANGGARAN_SEARCH_MAX}
            autoComplete="off"
            placeholder="Cari jenis, deskripsi, atau sanksi…"
            aria-invalid={Boolean(errors.q)}
            aria-describedby={errorId('q')}
            onChange={(event) => onFieldChange('q', event.target.value)}
          />
        </FormField>

        <FormField
          id="pelanggaran-jenis"
          label="Jenis pelanggaran"
          error={errors.jenis}
          hint="Cocokkan jenis persis, mis. Keterlambatan."
        >
          <Input
            id="pelanggaran-jenis"
            value={values.jenis}
            maxLength={PELANGGARAN_JENIS_MAX}
            autoComplete="off"
            placeholder="Mis. Keterlambatan"
            aria-invalid={Boolean(errors.jenis)}
            aria-describedby={errors.jenis ? errorId('jenis') : 'pelanggaran-jenis-hint'}
            onChange={(event) => onFieldChange('jenis', event.target.value)}
          />
        </FormField>

        {showWarga ? (
          <FormField
            id="pelanggaran-user_id"
            label="Warga"
            error={errors.user_id}
            hint={
              wargaError
                ? 'Daftar warga gagal dimuat.'
                : wargaDisabled
                  ? 'Filter warga memerlukan akses menu Data Warga.'
                  : undefined
            }
          >
            <NativeSelect
              id="pelanggaran-user_id"
              value={values.user_id}
              disabled={wargaUnavailable || wargaLoading}
              aria-invalid={Boolean(errors.user_id)}
              aria-describedby={
                errorId('user_id') ?? (wargaError ? 'pelanggaran-warga-options-error' : undefined)
              }
              onChange={(event) => onFieldChange('user_id', event.target.value)}
            >
              <NativeSelectOption value="">Semua warga</NativeSelectOption>
              {values.user_id && !hasSelectedWargaOption ? (
                <NativeSelectOption value={values.user_id}>Warga terpilih</NativeSelectOption>
              ) : null}
              {wargaOptions.map((option) => (
                <NativeSelectOption key={option.user_id} value={option.user_id}>
                  {formatWargaOptionLabel(option)}
                </NativeSelectOption>
              ))}
            </NativeSelect>
            {wargaError ? (
              <div className="flex flex-col gap-1">
                <p
                  id="pelanggaran-warga-options-error"
                  role="alert"
                  className="text-xs text-destructive"
                >
                  Daftar warga tidak tersedia saat ini.
                </p>
                {onRetryWarga ? (
                  <div>
                    <Button type="button" variant="outline" size="xs" onClick={onRetryWarga}>
                      Coba lagi
                    </Button>
                  </div>
                ) : null}
              </div>
            ) : null}
          </FormField>
        ) : null}

        <FormField id="pelanggaran-tanggal_dari" label="Dari tanggal" error={errors.tanggal_dari}>
          <Input
            id="pelanggaran-tanggal_dari"
            type="date"
            value={values.tanggal_dari}
            aria-invalid={Boolean(errors.tanggal_dari)}
            aria-describedby={errorId('tanggal_dari')}
            onChange={(event) => onFieldChange('tanggal_dari', event.target.value)}
          />
        </FormField>

        <FormField
          id="pelanggaran-tanggal_sampai"
          label="Sampai tanggal"
          error={errors.tanggal_sampai}
        >
          <Input
            id="pelanggaran-tanggal_sampai"
            type="date"
            value={values.tanggal_sampai}
            aria-invalid={Boolean(errors.tanggal_sampai)}
            aria-describedby={errorId('tanggal_sampai')}
            onChange={(event) => onFieldChange('tanggal_sampai', event.target.value)}
          />
        </FormField>
      </div>
    </section>
  )
}
