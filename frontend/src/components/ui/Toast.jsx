import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { cn } from '../../lib/cn'
import {
  AlertCircleIcon,
  CheckCircleIcon,
  InfoCircleIcon,
  WarningIcon,
  XIcon,
} from './icons'
import { ToastContext } from './toast-context'

const toastConfig = {
  success: {
    icon: CheckCircleIcon,
    iconClass: 'bg-success-soft text-success',
    role: 'status',
  },
  error: {
    icon: AlertCircleIcon,
    iconClass: 'bg-danger-soft text-danger',
    role: 'alert',
  },
  warning: {
    icon: WarningIcon,
    iconClass: 'bg-warning-soft text-warning',
    role: 'status',
  },
  info: {
    icon: InfoCircleIcon,
    iconClass: 'bg-info-soft text-info',
    role: 'status',
  },
}

function ToastItem({ toast, onDismiss }) {
  const config = toastConfig[toast.type] ?? toastConfig.info
  const Icon = config.icon

  return (
    <div
      role={config.role}
      className="pointer-events-auto flex w-full items-start gap-3 rounded-control border border-line bg-surface p-4 shadow-card"
    >
      <span className={cn('grid size-9 shrink-0 place-items-center rounded-full', config.iconClass)}>
        <Icon className="size-5" />
      </span>
      <div className="min-w-0 flex-1">
        {toast.title ? <p className="text-small font-semibold text-ink">{toast.title}</p> : null}
        {toast.message ? (
          <p className={cn('text-small text-muted', toast.title && 'mt-0.5')}>{toast.message}</p>
        ) : null}
      </div>
      <button
        type="button"
        onClick={() => onDismiss(toast.id)}
        aria-label="Tutup notifikasi"
        className="grid size-9 shrink-0 place-items-center rounded-full text-muted hover:bg-brand-soft hover:text-brand-dark focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand focus-visible:ring-offset-2 focus-visible:ring-offset-surface"
      >
        <XIcon className="size-4" />
      </button>
    </div>
  )
}

export function ToastProvider({ children, duration = 4000 }) {
  const [items, setItems] = useState([])
  const timers = useRef(new Map())
  const nextId = useRef(0)

  const dismiss = useCallback((id) => {
    const timer = timers.current.get(id)
    if (timer) {
      clearTimeout(timer)
      timers.current.delete(id)
    }
    setItems((current) => current.filter((item) => item.id !== id))
  }, [])

  useEffect(
    () => () => {
      timers.current.forEach((timer) => clearTimeout(timer))
      timers.current.clear()
    },
    [],
  )

  const push = useCallback(
    (item) => {
      const id = ++nextId.current
      setItems((current) => [...current, { ...item, id }])

      if (item.duration !== 0) {
        const timer = setTimeout(() => dismiss(id), item.duration ?? duration)
        timers.current.set(id, timer)
      }

      return id
    },
    [dismiss, duration],
  )

  const show = useCallback(
    (options) =>
      push({
        type: options.type ?? 'info',
        title: options.title,
        message: options.message,
        duration: options.duration,
      }),
    [push],
  )

  const success = useCallback(
    (title, message, options = {}) => show({ ...options, type: 'success', title, message }),
    [show],
  )
  const error = useCallback(
    (title, message, options = {}) => show({ ...options, type: 'error', title, message }),
    [show],
  )
  const warning = useCallback(
    (title, message, options = {}) => show({ ...options, type: 'warning', title, message }),
    [show],
  )
  const info = useCallback(
    (title, message, options = {}) => show({ ...options, type: 'info', title, message }),
    [show],
  )

  const api = useMemo(
    () => ({ show, success, error, warning, info, dismiss }),
    [show, success, error, warning, info, dismiss],
  )

  return (
    <ToastContext.Provider value={api}>
      {children}
      <div
        aria-live="polite"
        aria-atomic="false"
        className="pointer-events-none fixed inset-x-4 top-4 z-toast flex flex-col gap-2 sm:inset-x-auto sm:right-4 sm:w-96"
      >
        {items.map((item) => (
          <ToastItem key={item.id} toast={item} onDismiss={dismiss} />
        ))}
      </div>
    </ToastContext.Provider>
  )
}
