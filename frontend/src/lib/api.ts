import { getToken, redirectToLogin, sessionExpiredMessage } from './session'

// Satu pintu untuk semua permintaan ke server LearnTrace.
// Bentuk jawaban server: { success, message, data, error }.

const FALLBACK_BASE_URL = '/api/v1'

function resolveBaseUrl(): string {
  const configured = import.meta.env.VITE_API_BASE_URL
  const base =
    typeof configured === 'string' && configured.trim()
      ? configured.trim()
      : FALLBACK_BASE_URL
  return base.replace(/\/+$/, '')
}

export const API_BASE_URL = resolveBaseUrl()

export const NETWORK_ERROR_MESSAGE =
  'Tidak dapat terhubung ke server. Periksa koneksi lalu coba lagi.'

export type HttpMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'

export type QueryValue = string | number | boolean | null | undefined
export type QueryParams = Record<string, QueryValue | QueryValue[]>

export type ApiEnvelope<T> = {
  success: boolean
  message: string
  data?: T
  error?: unknown
}

export type ApiErrorOptions = {
  /** Jangan arahkan ke /login saat 401 (misalnya untuk permintaan login itu sendiri). */
  redirectOn401?: boolean
}

export type RequestOptions = ApiErrorOptions & {
  method?: HttpMethod
  body?: unknown
  query?: QueryParams
  headers?: Record<string, string>
  signal?: AbortSignal
}

export type DownloadOptions = Omit<RequestOptions, 'method' | 'body'> & {
  filename?: string
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string

  constructor(message: string, status = 0, code = 'UNKNOWN_ERROR') {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

export function isApiError(error: unknown): error is ApiError {
  return error instanceof ApiError
}

/** Pesan siap tampil untuk semua jenis kegagalan. */
export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) return error.message
  if (error instanceof Error && error.message) return error.message
  return 'Terjadi kesalahan. Coba lagi.'
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === 'AbortError'
}

function buildUrl(path: string, query?: QueryParams): string {
  let url: string

  if (/^https?:\/\//i.test(path)) {
    url = path
  } else {
    let cleanPath = path.startsWith('/') ? path : `/${path}`
    if (API_BASE_URL.endsWith('/api/v1') && cleanPath.startsWith('/api/v1/')) {
      cleanPath = cleanPath.slice('/api/v1'.length)
    } else if (API_BASE_URL.endsWith('/api/v1') && cleanPath === '/api/v1') {
      cleanPath = ''
    }
    url = `${API_BASE_URL}${cleanPath}`
  }

  if (!query) return url

  const params = new URLSearchParams()
  for (const [key, value] of Object.entries(query)) {
    if (value === undefined || value === null) continue
    if (Array.isArray(value)) {
      for (const item of value) {
        if (item !== undefined && item !== null) params.append(key, String(item))
      }
      continue
    }
    params.append(key, String(value))
  }

  const serialized = params.toString()
  if (!serialized) return url
  return url.includes('?') ? `${url}&${serialized}` : `${url}?${serialized}`
}

function serializeBody(body: unknown): BodyInit | undefined {
  if (body === undefined) return undefined
  if (
    body instanceof FormData ||
    body instanceof Blob ||
    body instanceof URLSearchParams ||
    typeof body === 'string'
  ) {
    return body
  }
  return JSON.stringify(body)
}

function isJsonBody(body: unknown): boolean {
  if (body === undefined) return false
  return !(
    body instanceof FormData ||
    body instanceof Blob ||
    body instanceof URLSearchParams ||
    typeof body === 'string'
  )
}

async function send(
  path: string,
  options: RequestOptions,
  accept: string,
): Promise<Response> {
  const headers = new Headers(options.headers)
  headers.set('Accept', accept)

  if (isJsonBody(options.body)) {
    headers.set('Content-Type', 'application/json')
  }

  const token = getToken()
  if (token) headers.set('Authorization', `Bearer ${token}`)

  try {
    return await fetch(buildUrl(path, options.query), {
      method: options.method ?? 'GET',
      headers,
      body: serializeBody(options.body),
      signal: options.signal,
    })
  } catch (error) {
    if (isAbortError(error)) throw error
    // Kesalahan jaringan: server mati, alamat salah, atau koneksi terputus.
    throw new ApiError(NETWORK_ERROR_MESSAGE, 0, 'NETWORK_ERROR')
  }
}

async function readEnvelope(
  response: Response,
): Promise<ApiEnvelope<unknown> | null> {
  const text = await response.text()
  if (!text) return null

  try {
    return JSON.parse(text) as ApiEnvelope<unknown>
  } catch {
    return null
  }
}

function readErrorCode(error: unknown): string | null {
  if (typeof error === 'string' && error) return error
  if (error && typeof error === 'object' && 'code' in error) {
    const code = (error as { code?: unknown }).code
    if (typeof code === 'string' && code) return code
  }
  return null
}

function defaultCode(status: number): string {
  if (status === 401) return 'UNAUTHENTICATED'
  if (status === 403) return 'FORBIDDEN'
  if (status === 404) return 'NOT_FOUND'
  if (status === 409) return 'CONFLICT'
  if (status === 422) return 'VALIDATION_ERROR'
  if (status >= 500) return 'INTERNAL_SERVER_ERROR'
  return 'HTTP_ERROR'
}

// Pemetaan pesan sesuai panduan §3 dan tabel kesalahan FE-01.
function resolveErrorMessage(
  status: number,
  code: string,
  serverMessage?: string,
): string {
  if (status === 0) return NETWORK_ERROR_MESSAGE
  if (code === 'INVALID_CREDENTIALS') return 'Email atau password salah.'
  if (code === 'ACCOUNT_INACTIVE') return 'Akun dinonaktifkan. Hubungi Admin.'
  if (status === 401) {
    return sessionExpiredMessage
  }
  if (status === 403) {
    return 'Anda tidak memiliki akses ke data ini.'
  }
  if (status === 404) return 'Data tidak ditemukan.'
  if (status === 409) {
    return serverMessage || 'Data bertentangan dengan aturan yang berlaku.'
  }
  if (status === 422 || code === 'VALIDATION_ERROR') {
    return serverMessage || 'Data yang dikirim belum lengkap atau formatnya salah.'
  }
  if (status >= 500) return 'Terjadi kesalahan di server. Coba lagi.'
  return serverMessage || 'Terjadi kesalahan. Coba lagi.'
}

function toApiError(
  response: Response,
  envelope: ApiEnvelope<unknown> | null,
): ApiError {
  const code = readErrorCode(envelope?.error) ?? defaultCode(response.status)
  const serverMessage =
    typeof envelope?.message === 'string' ? envelope.message : undefined

  return new ApiError(
    resolveErrorMessage(response.status, code, serverMessage),
    response.status,
    code,
  )
}

export async function request<T>(
  path: string,
  options: RequestOptions = {},
): Promise<T> {
  const response = await send(path, options, 'application/json')
  const envelope = await readEnvelope(response)

  if (response.status === 401 && options.redirectOn401 !== false) {
    redirectToLogin()
  }

  if (!response.ok || envelope?.success === false) {
    throw toApiError(response, envelope)
  }

  if (!envelope) {
    if (response.status === 204) {
      return undefined as T
    }
    throw new ApiError(
      'Respons server tidak dikenali.',
      response.status,
      'INVALID_RESPONSE',
    )
  }

  return envelope.data as T
}

/**
 * Seperti request(), tetapi mengembalikan amplop apa adanya untuk endpoint yang
 * memakai HTTP 200 dengan success=false, misalnya uji koneksi AI. Kegagalan
 * HTTP tetap dilempar sebagai ApiError.
 */
export async function requestEnvelope<T>(
  path: string,
  options: RequestOptions = {},
): Promise<ApiEnvelope<T>> {
  const response = await send(path, options, 'application/json')
  const envelope = await readEnvelope(response)

  if (response.status === 401 && options.redirectOn401 !== false) {
    redirectToLogin()
  }

  if (!response.ok) {
    throw toApiError(response, envelope)
  }

  if (!envelope) {
    if (response.status === 204) {
      return { success: true, message: '' }
    }
    throw new ApiError(
      'Respons server tidak dikenali.',
      response.status,
      'INVALID_RESPONSE',
    )
  }

  return envelope as ApiEnvelope<T>
}

function filenameFromHeader(header: string | null): string | null {
  if (!header) return null

  const encoded = /filename\*=UTF-8''([^;]+)/i.exec(header)
  if (encoded?.[1]) {
    try {
      return decodeURIComponent(encoded[1])
    } catch {
      return encoded[1]
    }
  }

  const plain = /filename="?([^";]+)"?/i.exec(header)
  return plain?.[1] ?? null
}

/** Unduh berkas (misalnya CSV) tanpa membuka isinya di log. */
export async function download(
  path: string,
  options: DownloadOptions = {},
): Promise<void> {
  const response = await send(
    path,
    { ...options, method: 'GET' },
    'application/octet-stream, text/csv;q=0.9, application/json;q=0.8',
  )

  if (response.status === 401 && options.redirectOn401 !== false) {
    redirectToLogin()
  }

  if (!response.ok) {
    throw toApiError(response, await readEnvelope(response))
  }

  if (typeof window === 'undefined' || typeof document === 'undefined') {
    return
  }

  const blob = await response.blob()
  const filename =
    options.filename ??
    filenameFromHeader(response.headers.get('Content-Disposition')) ??
    'unduhan'

  const objectUrl = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = objectUrl
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(objectUrl)
}

type ReadOptions = Omit<RequestOptions, 'method' | 'body'>

export const api = {
  get<T>(path: string, options?: ReadOptions) {
    return request<T>(path, { ...options, method: 'GET' })
  },
  post<T>(path: string, body?: unknown, options?: ReadOptions) {
    return request<T>(path, { ...options, method: 'POST', body })
  },
  put<T>(path: string, body?: unknown, options?: ReadOptions) {
    return request<T>(path, { ...options, method: 'PUT', body })
  },
  patch<T>(path: string, body?: unknown, options?: ReadOptions) {
    return request<T>(path, { ...options, method: 'PATCH', body })
  },
  delete<T>(path: string, options?: ReadOptions) {
    return request<T>(path, { ...options, method: 'DELETE' })
  },
  download,
}
