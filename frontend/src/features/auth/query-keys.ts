export const authKeys = {
  all: () => ['auth'] as const,
  me: () => ['auth', 'me'] as const,
  asramas: () => ['auth', 'asramas'] as const,
  menusRoot: () => ['auth', 'menus'] as const,
  menus: (asramaId: string | null) => ['auth', 'menus', asramaId ?? 'all'] as const,
}
