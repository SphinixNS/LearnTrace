import { cn } from '../../lib/cn'

const sizeClasses = {
  sm: 'size-4 border-2',
  md: 'size-5 border-2',
  lg: 'size-6 border-2',
}

export function Spinner({ size = 'md', className, label }) {
  return (
    <span
      role={label ? 'status' : undefined}
      aria-hidden={label ? undefined : 'true'}
      className={cn(
        'inline-block animate-spin rounded-full border-current border-r-transparent',
        sizeClasses[size],
        className,
      )}
    >
      {label ? <span className="sr-only">{label}</span> : null}
    </span>
  )
}
