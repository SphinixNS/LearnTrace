import { cn } from '../../lib/cn'
import { Icon } from './Icon'

export function Logo({
  compact = false,
  translucent = false,
}: {
  compact?: boolean
  translucent?: boolean
}) {
  return (
    <div
      className={cn(
        'flex items-center gap-[10px] font-heading font-extrabold tracking-[-0.04em]',
        compact ? 'text-[16px]' : 'text-[20px]',
      )}
    >
      <span
        className={cn(
          'flex items-center justify-center rounded-[9px] text-white',
          compact ? 'h-[29px] w-[29px]' : 'h-[34px] w-[34px]',
          translucent
            ? 'border border-[rgba(255,255,255,0.16)] bg-[rgba(255,255,255,0.12)]'
            : 'bg-brand',
        )}
      >
        <Icon name="eye" size={compact ? 17 : 19} />
      </span>
      <span>LearnTrace</span>
    </div>
  )
}
