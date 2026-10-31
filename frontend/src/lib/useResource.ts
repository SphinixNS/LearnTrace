import { useEffect, useState } from 'react'
import { ApiError, api, errorMessage } from './api'

type ResourceSnapshot<T> =
  | { key: string | null; status: 'loading' }
  | { key: string | null; status: 'empty' }
  | { key: string | null; status: 'not_found' }
  | { key: string | null; status: 'error'; error: string }
  | { key: string | null; status: 'ready'; data: T }

export type Resource<T> =
  | {
      status: 'ready'
      data: T
      retry: () => void
    }
  | {
      status: 'error'
      error: string
      retry: () => void
    }
  | { status: 'loading'; retry: () => void }
  | { status: 'empty'; retry: () => void }
  | { status: 'not_found'; retry: () => void }

export function useResource<T>(path: string | null): Resource<T> {
  const [attempt, setAttempt] = useState(0)
  const [snapshot, setSnapshot] = useState<ResourceSnapshot<T>>({
    key: null,
    status: 'loading',
  })
  const requestKey = path ? `${path}\u0000${attempt}` : null

  useEffect(() => {
    if (!path || !requestKey) return

    const controller = new AbortController()

    api
      .get<T>(path, { signal: controller.signal })
      .then((data) => {
        if (data == null || (Array.isArray(data) && data.length === 0)) {
          setSnapshot({ key: requestKey, status: 'empty' })
          return
        }
        setSnapshot({ key: requestKey, status: 'ready', data })
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted) return
        if (error instanceof ApiError && error.status === 404) {
          setSnapshot({ key: requestKey, status: 'not_found' })
          return
        }
        setSnapshot({
          key: requestKey,
          status: 'error',
          error: errorMessage(error),
        })
      })

    return () => controller.abort()
  }, [path, requestKey])

  const current = !path
    ? { key: null, status: 'not_found' as const }
    : snapshot.key === requestKey
      ? snapshot
      : { key: requestKey, status: 'loading' as const }

  return {
    ...current,
    retry: () => setAttempt((value) => value + 1),
  }
}
