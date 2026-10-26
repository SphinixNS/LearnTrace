import type { ReactNode } from 'react'
import { cn } from '../../lib/cn'
import { Icon } from './Icon'

export function BackLink({
  children,
  onClick,
}: {
  children: ReactNode
  onClick?: () => void
}) {
  return (
    <button
      className="mb-[25px] flex items-center gap-[5px] border-0 bg-transparent p-0 text-[11px] text-muted hover:text-brand"
      onClick={onClick}
      type="button"
    >
      <Icon name="back" size={17} /> {children}
    </button>
  )
}

export function TextLink({
  children,
  onClick,
  className,
}: {
  children: ReactNode
  onClick?: () => void
  className?: string
}) {
  return (
    <button
      className={cn(
        'flex items-center gap-1 border-0 bg-transparent text-[10px] font-bold text-brand',
        className,
      )}
      onClick={onClick}
      type="button"
    >
      {children}
    </button>
  )
}
