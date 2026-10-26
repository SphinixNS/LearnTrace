import type { ReactNode } from 'react'
import { cn } from '../../lib/cn'

export type ModalVariant = 'modal' | 'admin' | 'wide' | 'compact' | 'comparison'

const variantClasses: Record<ModalVariant, string> = {
  modal: 'max-w-[450px] rounded-[14px] p-7 shadow-[0_30px_90px_rgba(0,0,0,0.22)]',
  admin:
    'max-h-[calc(100vh-40px)] max-w-[500px] overflow-y-auto rounded-[13px] p-[23px] shadow-panel',
  wide: 'max-h-[calc(100vh-40px)] max-w-[900px] overflow-y-auto rounded-[13px] p-[23px] shadow-panel',
  compact:
    'max-h-[calc(100vh-40px)] max-w-[430px] overflow-y-auto rounded-[13px] p-[23px] shadow-panel',
  comparison: 'max-w-[840px] overflow-hidden rounded-[13px] p-[22px] shadow-panel',
}

export function Modal({
  variant = 'modal',
  onClose,
  children,
  className,
}: {
  variant?: ModalVariant
  onClose?: () => void
  children: ReactNode
  className?: string
}) {
  return (
    <div
      className="fixed inset-0 z-[90] flex items-center justify-center bg-[rgba(12,34,26,0.55)] p-5"
      onClick={onClose}
    >
      <section
        className={cn('w-full bg-surface', variantClasses[variant], className)}
        onClick={(event) => event.stopPropagation()}
      >
        {children}
      </section>
    </div>
  )
}
