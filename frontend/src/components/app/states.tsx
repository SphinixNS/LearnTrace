import type { ReactNode } from 'react'
import { cn } from '../../lib/cn'
import type { Resource } from '../../lib/useResource'
import { NotFoundPage } from '../../features/shared/StatePage'
import { Button } from './Button'
import { Icon } from './Icon'
import { Page } from './Page'

export function LoadingState({
  children = 'Memuat...',
  compact = false,
  className,
}: {
  children?: ReactNode
  compact?: boolean
  className?: string
}) {
  return (
    <div
      className={cn(
        'flex items-center justify-center gap-2 rounded-lg bg-[#f7f9f8] p-[10px] text-[8px] text-muted',
        compact ? 'mb-[8px] min-h-[36px]' : 'min-h-[70px]',
        className,
      )}
    >
      <i className="h-[17px] w-[17px] animate-spin rounded-full border-2 border-line border-t-brand" />
      <span>{children}</span>
    </div>
  )
}

export function ErrorState({
  title,
  children,
  compact = false,
  action,
  className,
}: {
  title?: string
  children?: ReactNode
  compact?: boolean
  action?: ReactNode
  className?: string
}) {
  return (
    <div
      className={cn(
        'rounded-lg bg-[#fbf0f1] p-[12px] text-[#8b4f5c]',
        compact && 'mb-[8px]',
        className,
      )}
    >
      {title ? <b className="text-[9px]">{title}</b> : null}
      {children ? <p className="mb-[9px] mt-[3px] text-[8px]">{children}</p> : null}
      {action}
    </div>
  )
}

export function MiniEmpty({
  icon,
  children,
  className,
}: {
  icon?: string
  children: ReactNode
  className?: string
}) {
  return (
    <div
      className={cn(
        'flex min-h-[85px] flex-col items-center justify-center rounded-lg bg-[#f7f9f8] p-[13px] text-center text-muted',
        className,
      )}
    >
      {icon ? <Icon name={icon} size={22} /> : null}
      <p className="mb-0 mt-[5px] text-[8px] leading-[1.5]">{children}</p>
    </div>
  )
}

export function EmptyState({
  icon = 'search',
  title,
  description,
  action,
}: {
  icon?: string
  title: string
  description: string
  action?: ReactNode
}) {
  return (
    <section className="flex min-h-[350px] flex-col items-center justify-center rounded-[12px] border border-line bg-surface text-center">
      <span className="flex h-[58px] w-[58px] items-center justify-center rounded-full bg-brand-soft text-brand">
        <Icon name={icon} size={26} />
      </span>
      <h2 className="mb-[4px] mt-[15px] font-heading text-[18px]">{title}</h2>
      <p className="text-[10px] text-muted">{description}</p>
      {action}
    </section>
  )
}

export function ResourceState<T>({
  resource,
  emptyTitle = 'Data belum tersedia',
  emptyDescription = 'Data ini belum memiliki informasi untuk ditampilkan.',
}: {
  resource: Resource<T>
  emptyTitle?: string
  emptyDescription?: string
}) {
  if (resource.status === 'ready') return null
  if (resource.status === 'not_found') return <NotFoundPage />

  return (
    <Page>
      {resource.status === 'loading' ? (
        <LoadingState>Memuat data...</LoadingState>
      ) : resource.status === 'empty' ? (
        <EmptyState description={emptyDescription} title={emptyTitle} />
      ) : (
        <ErrorState
          action={
            <Button onClick={resource.retry} variant="secondary">
              Coba lagi
            </Button>
          }
          title="Gagal memuat data."
        >
          {resource.error}
        </ErrorState>
      )}
    </Page>
  )
}
