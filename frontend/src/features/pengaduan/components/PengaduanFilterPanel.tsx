import { RefreshCw } from 'lucide-react'

import { Button } from '@/components/ui/button'
import { FormField } from '@/components/ui/form-field'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'

import type { KamarOption } from '../api'
import { PENGADUAN_STATUS_OPTIONS, type PengaduanFilterField } from '../constants'
import type { PengaduanFilterValues } from '../schemas'
import type { PengaduanFilterErrors } from '../utils'
import { formatKamarOptionLabel } from '../utils'

type PengaduanFilterPanelProps = {
  values: PengaduanFilterValues
  errors: PengaduanFilterErrors
  hasActiveFilters: boolean
  kamarOptions: KamarOption[]
  kamarLoading: boolean
  kamarError: unknown
  kamarDisabled: boolean
  onRetryKamar?: () => void
  onFieldChange: (field: PengaduanFilterField, value: string) => void
  onReset: () => void
}

export function PengaduanFilterPanel({
  values,
  errors,
  hasActiveFilters,
  kamarOptions,
  kamarLoading,
  kamarError,
  kamarDisabled,
  onRetryKamar,
  onFieldChange,
  onReset,
}: PengaduanFilterPanelProps) {
  const errorId = (field: PengaduanFilterField) =>
    errors[field] ? `pengaduan-${field}-error` : undefined
  const kamarUnavailable = kamarDisabled || Boolean(kamarError)

  return (
    <section aria-labelledby="pengaduan-filter-heading" className="flex flex-col gap-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-1">
          <h2 id="pengaduan-filter-heading" className="text-sm font-semibold">
            Filter pengaduan
          </h2>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Saring pengaduan berdasarkan status, kategori, atau kamar. Filter tersimpan di URL.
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
        <FormField id="pengaduan-status" label="Status pengaduan" error={errors.status}>
          <NativeSelect
            id="pengaduan-status"
            value={values.status}
            aria-invalid={Boolean(errors.status)}
            aria-describedby={errorId('status')}
            onChange={(event) => onFieldChange('status', event.target.value)}
          >
            {PENGADUAN_STATUS_OPTIONS.map((option) => (
              <NativeSelectOption key={option.value || 'all'} value={option.value}>
                {option.label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </FormField>

        <FormField id="pengaduan-kategori" label="Kategori" error={errors.kategori}>
          <Input
            id="pengaduan-kategori"
            type="search"
            value={values.kategori}
            maxLength={60}
            autoComplete="off"
            placeholder="Mis. Listrik atau Kebersihan"
            aria-invalid={Boolean(errors.kategori)}
            aria-describedby={errorId('kategori')}
            onChange={(event) => onFieldChange('kategori', event.target.value)}
          />
        </FormField>

        <FormField
          id="pengaduan-kamar_id"
          label="Kamar"
          error={errors.kamar_id}
          hint={
            kamarError
              ? 'Daftar kamar gagal dimuat.'
              : kamarDisabled
                ? 'Filter kamar memerlukan akses daftar kamar dan konteks asrama yang tersedia.'
                : undefined
          }
        >
          <NativeSelect
            id="pengaduan-kamar_id"
            value={values.kamar_id}
            disabled={kamarUnavailable || kamarLoading}
            aria-invalid={Boolean(errors.kamar_id)}
            aria-describedby={
              errorId('kamar_id') ?? (kamarError ? 'pengaduan-kamar-error' : undefined)
            }
            onChange={(event) => onFieldChange('kamar_id', event.target.value)}
          >
            <NativeSelectOption value="">Semua kamar</NativeSelectOption>
            {kamarOptions.map((option) => (
              <NativeSelectOption key={option.id} value={option.id}>
                {formatKamarOptionLabel(option)}
              </NativeSelectOption>
            ))}
          </NativeSelect>
          {kamarError ? (
            <div className="flex flex-col gap-1">
              <p id="pengaduan-kamar-error" role="alert" className="text-xs text-destructive">
                Daftar kamar tidak tersedia saat ini.
              </p>
              {onRetryKamar ? (
                <div>
                  <Button type="button" variant="outline" size="xs" onClick={onRetryKamar}>
                    Coba lagi
                  </Button>
                </div>
              ) : null}
            </div>
          ) : null}
        </FormField>
      </div>
    </section>
  )
}
