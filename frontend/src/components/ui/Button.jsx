import { forwardRef } from 'react'
import { cn } from '../../lib/cn'
import { Spinner } from './Spinner'

const variantClasses = {
  primary:
    'bg-brand text-white hover:bg-brand-dark focus-visible:ring-brand',
  secondary:
    'bg-brand-dark text-white hover:bg-brand-darker focus-visible:ring-brand-dark',
  outline:
    'border border-brand bg-surface text-brand hover:bg-brand-softer focus-visible:ring-brand',
  ghost:
    'bg-transparent text-brand-dark hover:bg-brand-soft focus-visible:ring-brand',
  danger:
    'bg-danger text-white hover:bg-danger-dark focus-visible:ring-danger',
}

const sizeClasses = {
  sm: 'h-10 px-3.5 text-small',
  md: 'h-input px-5 text-body',
  lg: 'h-14 px-6 text-body',
}

export const Button = forwardRef(function Button(
  {
    variant = 'primary',
    size = 'md',
    loading = false,
    fullWidth = false,
    disabled = false,
    className,
    children,
    type = 'button',
    ...props
  },
  ref,
) {
  return (
    <button
      ref={ref}
      type={type}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      className={cn(
        'inline-flex select-none items-center justify-center gap-2 whitespace-nowrap rounded-control font-body font-semibold transition-all duration-200 hover:-translate-y-0.5 active:translate-y-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-offset-2 focus-visible:ring-offset-page disabled:cursor-not-allowed disabled:opacity-60',
        variantClasses[variant],
        sizeClasses[size],
        fullWidth && 'w-full',
        className,
      )}
      {...props}
    >
      {loading ? (
        <Spinner size={size === 'sm' ? 'sm' : 'md'} className="shrink-0" />
      ) : null}
      <span>{children}</span>
    </button>
  )
})
