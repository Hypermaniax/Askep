export const pengaduanKeys = {
  all: ['pengaduan'] as const,
  lists: () => [...pengaduanKeys.all, 'list'] as const,
  list: (
    scope: string,
    params: {
      status?: string
      kategori?: string
      kamar_id?: string
      page: number
      perPage: number
    },
  ) => [...pengaduanKeys.lists(), scope, params] as const,
  detail: (scope: string, id: string) => [...pengaduanKeys.all, 'detail', scope, id] as const,
  foto: (scope: string, id: string) => [...pengaduanKeys.all, 'foto', scope, id] as const,
  kamarOptions: (scope: string) => [...pengaduanKeys.all, 'kamar-options', scope] as const,
}
