import { cn } from '../../lib/cn'
import { Button } from './Button'
import { AlertCircleIcon, InboxIcon } from './icons'
import { Spinner } from './Spinner'

export function Skeleton({ className, ...props }) {
  return (
    <span
      aria-hidden="true"
      className={cn('block animate-pulse rounded-md bg-line', className)}
      {...props}
    />
  )
}

export function LoadingState({
  title = 'Memuat data...',
  description = 'Mohon tunggu sebentar.',
  className,
}) {
  return (
    <div
      role="status"
      aria-live="polite"
      className={cn('flex flex-col items-center justify-center px-6 py-10 text-center', className)}
    >
      <Spinner size="lg" className="text-brand" />
      <p className="mt-3 text-small font-semibold text-ink">{title}</p>
      {description ? <p className="mt-1 text-small text-muted">{description}</p> : null}
    </div>
  )
}

export function ErrorState({
  title = 'Data belum bisa dimuat',
  description = 'Periksa koneksi internet, lalu coba lagi.',
  retryLabel = 'Coba lagi',
  onRetry,
  className,
}) {
  return (
    <div
      role="alert"
      className={cn('flex flex-col items-center justify-center px-6 py-10 text-center', className)}
    >
      <span className="grid size-12 place-items-center rounded-full bg-danger-soft text-danger">
        <AlertCircleIcon className="size-6" />
      </span>
      <p className="mt-3 text-small font-semibold text-ink">{title}</p>
      {description ? <p className="mt-1 max-w-md text-small text-muted">{description}</p> : null}
      {onRetry ? (
        <Button variant="outline" size="sm" className="mt-4" onClick={onRetry}>
          {retryLabel}
        </Button>
      ) : null}
    </div>
  )
}

export function EmptyState({
  title = 'Belum ada data',
  description = 'Data yang ditambahkan akan muncul di sini.',
  action,
  className,
}) {
  return (
    <div
      role="status"
      className={cn('flex flex-col items-center justify-center px-6 py-10 text-center', className)}
    >
      <span className="grid size-12 place-items-center rounded-full bg-brand-soft text-brand">
        <InboxIcon className="size-6" />
      </span>
      <p className="mt-3 text-small font-semibold text-ink">{title}</p>
      {description ? <p className="mt-1 max-w-md text-small text-muted">{description}</p> : null}
      {action ? <div className="mt-4">{action}</div> : null}
    </div>
  )
}

export function AsyncBoundary({
  loading = false,
  error = false,
  empty = false,
  onRetry,
  loadingProps = {},
  errorProps = {},
  emptyProps = {},
  children,
}) {
  if (loading) return <LoadingState {...loadingProps} />
  if (error) {
    const errorDescription =
      typeof error === 'string' ? error : error instanceof Error ? error.message : undefined

    return (
      <ErrorState
        description={errorDescription}
        onRetry={onRetry}
        {...errorProps}
      />
    )
  }
  if (empty) return <EmptyState {...emptyProps} />
  return children
}
