export const tamuKeys = {
  all: ['tamu'] as const,
  lists: () => [...tamuKeys.all, 'list'] as const,
  list: (
    scope: string,
    params: {
      tanggal_dari?: string
      tanggal_sampai?: string
      page: number
      perPage: number
    },
  ) => [...tamuKeys.lists(), scope, params] as const,
  wargaOptions: (scope: string) => [...tamuKeys.all, 'warga-options', scope] as const,
}
