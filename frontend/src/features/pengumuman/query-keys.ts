export const pengumumanKeys = {
  all: ['pengumuman'] as const,
  lists: () => [...pengumumanKeys.all, 'list'] as const,
  list: (scope: string, params: { page: number; perPage: number }) =>
    [...pengumumanKeys.lists(), scope, params] as const,
}
