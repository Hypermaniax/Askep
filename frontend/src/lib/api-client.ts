const DEFAULT_API_BASE_URL = 'http://localhost:8080/api/v1'

export const AUTH_UNAUTHORIZED_EVENT = 'askep:unauthorized'
export const AUTH_SESSION_CLEARED_EVENT = 'askep:session-cleared'
export const AUTH_SESSION_ESTABLISHED_EVENT = 'askep:session-established'

let activeAsramaId: string | null = null

export function setActiveAsramaId(value: string | null) {
  activeAsramaId = value
}

export function getActiveAsramaId(): string | null {
  return activeAsramaId
}

export type ApiErrorDetail = {
  field: string
  message: string
}

type ErrorEnvelope = {
  error?: {
    code?: string
    message?: string
    details?: ApiErrorDetail[] | null
  }
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly details: ApiErrorDetail[] | null

  constructor(
    status: number,
    code: string,
    message: string,
    details: ApiErrorDetail[] | null = null,
  ) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.details = details
  }
}

function getBaseUrl(): string {
  const configured = import.meta.env.VITE_API_BASE_URL as string | undefined
  return (configured?.trim() || DEFAULT_API_BASE_URL).replace(/\/$/, '')
}

async function readPayload(response: Response): Promise<unknown> {
  const text = await response.text()
  if (!text) {
    return null
  }
  try {
    return JSON.parse(text) as unknown
  } catch {
    return null
  }
}

export function resolveApiAssetUrl(path: string | null | undefined): string | null {
  if (!path) {
    return null
  }
  if (/^(?:https?:)?\/\//i.test(path) || path.startsWith('data:') || path.startsWith('blob:')) {
    return path
  }
  const base = getBaseUrl()
  if (base.startsWith('/')) {
    return path.startsWith('/') ? path : `/${path}`
  }
  const origin = new URL(base).origin
  return `${origin}${path.startsWith('/') ? path : `/${path}`}`
}

export async function apiRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers)
  headers.set('Accept', 'application/json')

  if (init.body && !(init.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  if (activeAsramaId && !headers.has('X-Asrama-Id')) {
    headers.set('X-Asrama-Id', activeAsramaId)
  }

  const normalizedPath = path.startsWith('/') ? path : `/${path}`
  const response = await fetch(`${getBaseUrl()}${normalizedPath}`, {
    ...init,
    credentials: 'include',
    headers,
  })
  const payload = await readPayload(response)

  if (
    response.status === 401 &&
    normalizedPath !== '/auth/login' &&
    normalizedPath !== '/auth/register' &&
    typeof window !== 'undefined'
  ) {
    window.dispatchEvent(new Event(AUTH_UNAUTHORIZED_EVENT))
  }

  if (!response.ok) {
    const envelope = payload as ErrorEnvelope | null
    const error = envelope?.error
    const details = Array.isArray(error?.details) ? error.details : null
    throw new ApiError(
      response.status,
      error?.code ?? 'HTTP_ERROR',
      error?.message ?? `Permintaan gagal (${response.status})`,
      details,
    )
  }

  if (response.status === 204) {
    return undefined as T
  }
  return payload as T
}

export const apiClient = {
  get<T>(path: string, init?: RequestInit): Promise<T> {
    return apiRequest<T>(path, { ...init, method: 'GET' })
  },
  post<T>(path: string, body?: unknown, init?: RequestInit): Promise<T> {
    return apiRequest<T>(path, {
      ...init,
      method: 'POST',
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  },
  patch<T>(path: string, body?: unknown, init?: RequestInit): Promise<T> {
    return apiRequest<T>(path, {
      ...init,
      method: 'PATCH',
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  },
  request: apiRequest,
}
