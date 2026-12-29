import { RefreshCw } from 'lucide-react'

import { Button } from '@/components/ui/button'
import { FormField } from '@/components/ui/form-field'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'

import type { LaporanJenis } from '../api'
import {
  KONDISI_INVENTARIS_OPTIONS,
  LAPORAN_FILTER_FIELDS,
  LAPORAN_OPTIONS,
  STATUS_PENGHUNI_OPTIONS,
  type LaporanFilterField,
} from '../constants'
import type { LaporanFilterValues } from '../schemas'
import type { LaporanFilterErrors } from '../utils'

type LaporanFilterPanelProps = {
  jenis: LaporanJenis
  values: LaporanFilterValues
  errors: LaporanFilterErrors
  hasActiveFilters: boolean
  onJenisChange: (jenis: LaporanJenis) => void
  onFieldChange: (field: LaporanFilterField, value: string) => void
  onReset: () => void
}

export function LaporanFilterPanel({
  jenis,
  values,
  errors,
  hasActiveFilters,
  onJenisChange,
  onFieldChange,
  onReset,
}: LaporanFilterPanelProps) {
  const selectedOption = LAPORAN_OPTIONS.find((option) => option.value === jenis)
  const fields = LAPORAN_FILTER_FIELDS[jenis]
  const hasField = (field: LaporanFilterField) => (fields as readonly string[]).includes(field)

  const errorId = (field: LaporanFilterField) =>
    errors[field] ? `laporan-${field}-error` : undefined

  return (
    <section aria-labelledby="laporan-filter-heading" className="flex flex-col gap-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
        <div className="flex flex-col gap-1">
          <h2 id="laporan-filter-heading" className="text-sm font-semibold">
            Filter laporan
          </h2>
          <p className="max-w-2xl text-sm text-muted-foreground">
            Pilih jenis laporan lalu sesuaikan periode atau tanggal sebelum melihat dan mengunduh
            data.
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
        <FormField id="laporan-jenis" label="Jenis laporan" hint={selectedOption?.description}>
          <NativeSelect
            id="laporan-jenis"
            value={jenis}
            onChange={(event) => onJenisChange(event.target.value as LaporanJenis)}
          >
            {LAPORAN_OPTIONS.map((option) => (
              <NativeSelectOption key={option.value} value={option.value}>
                {option.label}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </FormField>

        {hasField('periode') ? (
          <FormField
            id="laporan-periode"
            label="Periode"
            error={errors.periode}
            hint="Kosongkan untuk menampilkan semua periode."
          >
            <Input
              id="laporan-periode"
              type="month"
              value={values.periode}
              aria-invalid={Boolean(errors.periode)}
              aria-describedby={errorId('periode')}
              onChange={(event) => onFieldChange('periode', event.target.value)}
            />
          </FormField>
        ) : null}

        {hasField('status') ? (
          <FormField id="laporan-status" label="Status penghuni" error={errors.status}>
            <NativeSelect
              id="laporan-status"
              value={values.status}
              aria-invalid={Boolean(errors.status)}
              aria-describedby={errorId('status')}
              onChange={(event) => onFieldChange('status', event.target.value)}
            >
              {STATUS_PENGHUNI_OPTIONS.map((option) => (
                <NativeSelectOption key={option.value} value={option.value}>
                  {option.label}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          </FormField>
        ) : null}

        {hasField('kondisi') ? (
          <FormField id="laporan-kondisi" label="Kondisi inventaris" error={errors.kondisi}>
            <NativeSelect
              id="laporan-kondisi"
              value={values.kondisi}
              aria-invalid={Boolean(errors.kondisi)}
              aria-describedby={errorId('kondisi')}
              onChange={(event) => onFieldChange('kondisi', event.target.value)}
            >
              {KONDISI_INVENTARIS_OPTIONS.map((option) => (
                <NativeSelectOption key={option.value} value={option.value}>
                  {option.label}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          </FormField>
        ) : null}

        {hasField('tanggal_dari') ? (
          <FormField
            id="laporan-tanggal_dari"
            label="Dari tanggal"
            error={errors.tanggal_dari}
            hint="Kosongkan untuk tanpa batas awal."
          >
            <Input
              id="laporan-tanggal_dari"
              type="date"
              value={values.tanggal_dari}
              aria-invalid={Boolean(errors.tanggal_dari)}
              aria-describedby={errorId('tanggal_dari')}
              onChange={(event) => onFieldChange('tanggal_dari', event.target.value)}
            />
          </FormField>
        ) : null}

        {hasField('tanggal_sampai') ? (
          <FormField
            id="laporan-tanggal_sampai"
            label="Sampai tanggal"
            error={errors.tanggal_sampai}
            hint="Kosongkan untuk tanpa batas akhir."
          >
            <Input
              id="laporan-tanggal_sampai"
              type="date"
              value={values.tanggal_sampai}
              aria-invalid={Boolean(errors.tanggal_sampai)}
              aria-describedby={errorId('tanggal_sampai')}
              onChange={(event) => onFieldChange('tanggal_sampai', event.target.value)}
            />
          </FormField>
        ) : null}
      </div>
    </section>
  )
}
