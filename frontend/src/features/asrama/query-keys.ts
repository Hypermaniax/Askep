export const asramaKeys = {
  all: (scope: string) => ['asrama', scope] as const,
  list: (scope: string) => [...asramaKeys.all(scope), 'list'] as const,
}
