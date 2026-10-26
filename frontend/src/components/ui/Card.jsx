import { cn } from '../../lib/cn'

export function Card({ as: Tag = 'div', padded = true, className, children, ...props }) {
  return (
    <Tag
      className={cn(
        'rounded-card border border-line bg-surface',
        padded && 'p-6',
        className,
      )}
      {...props}
    >
      {children}
    </Tag>
  )
}

export function CardHeader({ title, description, action, className, children }) {
  return (
    <div className={cn('flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between', className)}>
      <div className="min-w-0">
        {title ? (
          <h3 className="font-heading text-h3 font-bold tracking-tight text-brand-dark">{title}</h3>
        ) : null}
        {description ? <p className="mt-1 text-small text-muted">{description}</p> : null}
        {children}
      </div>
      {action ? <div className="shrink-0">{action}</div> : null}
    </div>
  )
}

export function StatCard({ value, label, hint, icon, className }) {
  return (
    <Card className={cn('relative flex min-h-stat flex-col p-6', className)}>
      <p className="font-heading text-h1 font-bold tracking-tight text-brand-dark">{value}</p>
      <p className="mt-2 text-small text-muted">{label}</p>
      {hint ? <p className="mt-1 text-caption text-muted">{hint}</p> : null}
      {icon ? (
        <span className="absolute right-5 top-5 grid size-10 place-items-center rounded-control bg-brand-soft text-brand">
          {icon}
        </span>
      ) : null}
    </Card>
  )
}
