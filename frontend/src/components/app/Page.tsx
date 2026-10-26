import type { ReactNode } from 'react'
import { cn } from '../../lib/cn'

export function Page({
  children,
  className,
}: {
  children: ReactNode
  className?: string
}) {
  return (
    <div
      className={cn(
        'mx-auto max-w-[1380px] px-[clamp(28px,4vw,58px)] pb-[70px] pt-[42px]',
        className,
      )}
    >
      {children}
    </div>
  )
}

export function Eyebrow({
  children,
  light = false,
  className,
}: {
  children: ReactNode
  light?: boolean
  className?: string
}) {
  return (
    <span
      className={cn(
        'mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em]',
        light ? 'text-[#b9d2c8]' : 'text-brand',
        className,
      )}
    >
      {children}
    </span>
  )
}

export function PageHeader({
  eyebrow,
  title,
  copy,
  action,
}: {
  eyebrow: string
  title: string
  copy?: string
  action?: ReactNode
}) {
  return (
    <div className="mb-[27px] flex items-end justify-between">
      <div>
        <Eyebrow>{eyebrow}</Eyebrow>
        <h1 className="mb-[5px] font-heading text-[30px] tracking-[-0.04em]">
          {title}
        </h1>
        {copy ? <p className="m-0 text-[12px] text-muted">{copy}</p> : null}
      </div>
      {action}
    </div>
  )
}

export function ContentCard({
  children,
  className,
}: {
  children: ReactNode
  className?: string
}) {
  return (
    <section
      className={cn(
        'mb-[14px] rounded-[11px] border border-line bg-surface p-[23px]',
        className,
      )}
    >
      {children}
    </section>
  )
}

export function SectionHead({
  eyebrow,
  title,
  action,
}: {
  eyebrow?: string
  title: string
  action?: ReactNode
}) {
  return (
    <div className="mb-[13px] flex items-end justify-between">
      <div>
        {eyebrow ? <Eyebrow>{eyebrow}</Eyebrow> : null}
        <h2 className="m-0 font-heading text-[18px] tracking-[-0.03em]">
          {title}
        </h2>
      </div>
      {action}
    </div>
  )
}
