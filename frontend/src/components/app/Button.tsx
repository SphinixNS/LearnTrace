import type { ReactNode } from 'react'
import { cn } from '../../lib/cn'

export type ButtonVariant = 'primary' | 'secondary' | 'ghost' | 'danger'

const variantClasses: Record<ButtonVariant, string> = {
  primary: 'bg-brand text-white hover:bg-brand-hover hover:-translate-y-px',
  secondary: 'bg-surface border-line hover:border-[#b9c9c1] hover:bg-[#f9fbfa]',
  ghost: 'bg-transparent hover:border-[#b9c9c1] hover:bg-[#f9fbfa]',
  danger: 'bg-danger text-white hover:bg-danger-dark',
}

export function Button({
  children,
  variant = 'primary',
  onClick,
  disabled,
  type = 'button',
  className,
}: {
  children: ReactNode
  variant?: ButtonVariant
  onClick?: () => void
  disabled?: boolean
  type?: 'button' | 'submit'
  className?: string
}) {
  return (
    <button
      className={cn(
        'inline-flex min-h-[40px] cursor-pointer items-center justify-center gap-[7px] rounded-lg border border-transparent px-[17px] text-[12px] font-bold transition duration-200 disabled:cursor-not-allowed disabled:opacity-45',
        variantClasses[variant],
        className,
      )}
      disabled={disabled}
      onClick={onClick}
      type={type}
    >
      {children}
    </button>
  )
}
