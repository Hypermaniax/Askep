import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'

import { useAuth } from '@/lib/auth-context'

export function ActiveAsramaPicker() {
  const { user, isSuperAdmin, asramas, activeAsrama, activeAsramaId, selectAsrama } = useAuth()
  if (!user) return null

  if (isSuperAdmin) {
    return (
      <div className="flex flex-wrap items-center gap-2">
        <span className="inline-flex items-center border-2 border-border bg-secondary px-2 py-1 font-display text-[10px] tracking-[0.12em] text-secondary-foreground uppercase shadow-hard-sm">
          Super Admin
        </span>
        <Label htmlFor="active-asrama" className="text-xs whitespace-nowrap">
          Asrama aktif
        </Label>
        <NativeSelect
          id="active-asrama"
          className="w-auto min-w-40"
          value={activeAsramaId ?? ''}
          onChange={(event) => selectAsrama(event.target.value || null)}
        >
          <NativeSelectOption value="">Semua Asrama</NativeSelectOption>
          {asramas.map((item) => (
            <NativeSelectOption key={item.id} value={item.id}>
              {item.nama}
            </NativeSelectOption>
          ))}
        </NativeSelect>
      </div>
    )
  }

  if (asramas.length > 1) {
    return (
      <div className="flex items-center gap-2">
        <Label htmlFor="active-asrama" className="text-xs whitespace-nowrap">
          Asrama aktif
        </Label>
        <NativeSelect
          id="active-asrama"
          className="w-auto min-w-40"
          value={activeAsramaId ?? ''}
          onChange={(event) => selectAsrama(event.target.value || null)}
        >
          {asramas.map((item) => (
            <NativeSelectOption key={item.id} value={item.id}>
              {item.role_nama ? `${item.nama} — ${item.role_nama}` : item.nama}
            </NativeSelectOption>
          ))}
        </NativeSelect>
      </div>
    )
  }

  return (
    <span className="inline-flex items-center gap-2 border-2 border-border bg-card px-2.5 py-1.5 text-xs font-medium shadow-hard-sm">
      <span className="size-2 bg-primary" aria-hidden="true" />
      {activeAsrama ? activeAsrama.nama : 'Calon Warga'}
    </span>
  )
}
