import type { ReactNode } from 'react'
import { cn } from '../../lib/cn'
import type { IndicatorLevel, Tone } from '../../app/types'

const toneClasses: Record<Tone, string> = {
  neutral: 'bg-[#edf0ee] text-[#5f6b66]',
  blue: 'bg-blue-soft text-blue',
  green: 'bg-brand-soft text-brand',
  purple: 'bg-purple-soft text-purple',
  amber: 'bg-amber-soft text-amber',
  pink: 'bg-pink-soft text-pink',
}

export function Badge({
  children,
  tone = 'neutral',
  className,
}: {
  children: ReactNode
  tone?: Tone
  className?: string
}) {
  return (
    <span
      className={cn(
        'inline-flex items-center whitespace-nowrap rounded-full px-[9px] py-[6px] text-[9px] font-bold leading-none',
        toneClasses[tone],
        className,
      )}
    >
      {children}
    </span>
  )
}

export function LevelBadge({ level }: { level: IndicatorLevel }) {
  return (
    <Badge
      tone={level === 'Tinggi' ? 'pink' : level === 'Sedang' ? 'amber' : 'green'}
    >
      {level}
    </Badge>
  )
}
