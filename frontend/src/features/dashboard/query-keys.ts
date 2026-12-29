export const dashboardKeys = {
  all: ['dashboard'] as const,
  detail: (scope: string) => [...dashboardKeys.all, scope] as const,
}
