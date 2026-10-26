import type { ReactNode } from 'react'
import { cn } from '../../lib/cn'

export function IndicatorNote({
  children,
  prominent = false,
  compact = false,
  className,
}: {
  children: ReactNode
  prominent?: boolean
  compact?: boolean
  className?: string
}) {
  return (
    <div
      className={cn(
        'flex items-center gap-[7px] bg-[#f6f3ea] text-[#756849]',
        compact
          ? 'rounded-[7px] border border-[#eae2cd] p-[8px_10px] text-[8px] leading-[1.45]'
          : 'border-t border-[#eae2cd] p-[9px_20px] text-[9px]',
        prominent && 'mb-[15px] rounded-lg border border-[#eae2cd]',
        className,
      )}
    >
      {children}
    </div>
  )
}
