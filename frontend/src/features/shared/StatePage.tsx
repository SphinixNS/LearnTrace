import type { ReactNode } from 'react'
import { useNavigate } from 'react-router-dom'
import { roleHome } from '../../app/nav'
import { useAuth } from '../../context/auth-context'
import { Button } from '../../components/app/Button'

export function StatePage({
  code,
  title,
  copy,
  actionLabel,
  onAction,
  action,
}: {
  code: string
  title: string
  copy: string
  actionLabel?: string
  onAction?: () => void
  action?: ReactNode
}) {
  return (
    <div className="flex min-h-[calc(100vh-60px)] flex-col items-center justify-center p-[30px] text-center">
      <span className="font-heading text-[52px] font-extrabold tracking-[-0.06em] text-brand">
        {code}
      </span>
      <h1 className="my-0 mb-2 mt-1 font-heading text-[30px]">{title}</h1>
      <p className="mb-5 max-w-[430px] text-[11px] text-muted">{copy}</p>
      {action ??
        (actionLabel ? <Button onClick={onAction}>{actionLabel}</Button> : null)}
    </div>
  )
}

export function AccessDeniedPage() {
  const { role } = useAuth()
  const navigate = useNavigate()
  return (
    <StatePage
      actionLabel="Kembali ke dashboard"
      code="403"
      copy="Kamu tidak memiliki akses ke halaman ini."
      onAction={() => navigate(role ? roleHome[role] : '/login')}
      title="Akses ditolak"
    />
  )
}

export function NotFoundPage() {
  const { role } = useAuth()
  const navigate = useNavigate()
  return (
    <StatePage
      actionLabel="Kembali ke dashboard"
      code="404"
      copy="Halaman yang kamu cari tidak tersedia atau sudah dipindahkan."
      onAction={() => navigate(role ? roleHome[role] : '/login')}
      title="Halaman tidak ditemukan"
    />
  )
}

export function SessionEndedPage() {
  const { logout } = useAuth()
  const navigate = useNavigate()
  return (
    <StatePage
      actionLabel="Kembali ke login"
      code="SESI"
      copy="Sesi kamu telah berakhir. Masuk kembali untuk melanjutkan."
      onAction={() => {
        logout()
        navigate('/login')
      }}
      title="Sesi berakhir"
    />
  )
}
