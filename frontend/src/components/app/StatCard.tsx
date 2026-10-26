import { cn } from '../../lib/cn'
import { Icon } from './Icon'

const toneClasses: Record<string, string> = {
  blue: 'bg-blue-soft text-blue',
  green: 'bg-brand-soft text-brand',
  purple: 'bg-purple-soft text-purple',
  amber: 'bg-amber-soft text-amber',
  pink: 'bg-pink-soft text-pink',
}

export function StatCard({
  icon,
  label,
  value,
  detail,
  tone,
}: {
  icon: string
  label: string
  value: string
  detail: string
  tone: string
}) {
  return (
    <article className="flex items-center gap-[15px] rounded-[11px] border border-line bg-surface p-[18px] max-[760px]:flex-col max-[760px]:items-start max-[760px]:gap-2">
      <span
        className={cn(
          'flex h-[40px] w-[40px] items-center justify-center rounded-[9px]',
          toneClasses[tone] ?? toneClasses.green,
        )}
      >
        <Icon name={icon} />
      </span>
      <div>
        <span className="block text-[9px] font-semibold text-muted">
          {label}
        </span>
        <strong className="my-[2px] block font-heading text-[22px] leading-[1.1]">
          {value}
        </strong>
        <small className="block text-[8px] text-muted">{detail}</small>
      </div>
    </article>
  )
}
