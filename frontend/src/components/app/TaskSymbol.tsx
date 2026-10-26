import { cn } from '../../lib/cn'

export function TaskSymbol({
  children,
  small = false,
  className,
}: {
  children: string
  small?: boolean
  className?: string
}) {
  return (
    <div
      className={cn(
        'flex shrink-0 items-center justify-center rounded-[10px] bg-brand-soft font-heading text-[12px] font-extrabold text-brand',
        small ? 'h-[38px] w-[38px]' : 'h-[48px] w-[48px]',
        className,
      )}
    >
      {children}
    </div>
  )
}
