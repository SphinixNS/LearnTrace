import { cn } from '../../lib/cn'

const toneClasses = {
  low: 'bg-level-low-soft text-level-low',
  mid: 'bg-level-mid-soft text-level-mid',
  high: 'bg-level-high-soft text-level-high',
  info: 'bg-info-soft text-info',
  brand: 'bg-brand-soft text-brand',
  neutral: 'bg-closed-soft text-closed',
  closed: 'bg-closed-soft text-closed',
}

const statusConfig = {
  'belum mulai': { label: 'Belum Mulai', tone: 'neutral' },
  'not_started': { label: 'Belum Mulai', tone: 'neutral' },
  'sedang dikerjakan': { label: 'Sedang Dikerjakan', tone: 'mid' },
  'in_progress': { label: 'Sedang Dikerjakan', tone: 'mid' },
  'sudah submit': { label: 'Sudah Submit', tone: 'info' },
  'submitted': { label: 'Sudah Submit', tone: 'info' },
  'sudah dinilai': { label: 'Sudah Dinilai', tone: 'low' },
  'graded': { label: 'Sudah Dinilai', tone: 'low' },
  'ditutup': { label: 'Ditutup', tone: 'closed' },
  'closed': { label: 'Ditutup', tone: 'closed' },
  'draf': { label: 'Draf', tone: 'neutral' },
  'draft': { label: 'Draf', tone: 'neutral' },
  'aktif': { label: 'Aktif', tone: 'brand' },
  'active': { label: 'Aktif', tone: 'brand' },
  'selesai': { label: 'Selesai', tone: 'low' },
  'done': { label: 'Selesai', tone: 'low' },
}

const levelConfig = {
  rendah: { label: 'Rendah', tone: 'low' },
  low: { label: 'Rendah', tone: 'low' },
  sedang: { label: 'Sedang', tone: 'mid' },
  mid: { label: 'Sedang', tone: 'mid' },
  tinggi: { label: 'Tinggi', tone: 'high' },
  high: { label: 'Tinggi', tone: 'high' },
}

export function Badge({ tone = 'neutral', dot = false, className, children }) {
  return (
    <span
      className={cn(
        'inline-flex items-center gap-1.5 rounded-full px-3 py-1.5 text-small font-semibold leading-none',
        toneClasses[tone] ?? toneClasses.neutral,
        className,
      )}
    >
      {dot ? <span aria-hidden="true" className="size-1.5 rounded-full bg-current" /> : null}
      {children}
    </span>
  )
}

export function StatusBadge({ status, dot = false, className }) {
  const key = String(status ?? '').trim().toLowerCase()
  const config = statusConfig[key]
  const label = config?.label ?? status ?? 'Tidak diketahui'
  const tone = config?.tone ?? 'neutral'

  return (
    <Badge tone={tone} dot={dot} className={className}>
      {label}
    </Badge>
  )
}

export function LevelBadge({ level, dot = false, className }) {
  const key = String(level ?? '').trim().toLowerCase()
  const config = levelConfig[key]
  const label = config?.label ?? level ?? 'Tidak diketahui'
  const tone = config?.tone ?? 'neutral'

  return (
    <Badge tone={tone} dot={dot} className={className}>
      {label}
    </Badge>
  )
}
