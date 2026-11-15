import { useState } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { useAuth } from '../../context/auth-context'
import { navByRole } from '../../app/nav'
import { cn } from '../../lib/cn'
import { Avatar } from '../app/Avatar'
import { Icon } from '../app/Icon'
import { Logo } from '../app/Logo'

const roleLabel = {
  student: 'Siswa',
  teacher: 'Guru',
  admin: 'Admin',
} as const

function initials(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean)
  return words.length > 1
    ? `${words[0][0]}${words[1][0]}`.toUpperCase()
    : (words[0]?.slice(0, 2).toUpperCase() ?? 'U')
}

export function AppShell() {
  const { role, user, logout } = useAuth()
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)

  if (!role || !user) return null

  const identityInitials = initials(user.name)
  const items = navByRole[role]

  const handleLogout = () => {
    logout()
    navigate('/login')
  }

  return (
    <div className="min-h-screen">
      <aside
        className={cn(
          'fixed bottom-0 left-0 top-0 z-20 flex w-[236px] flex-col border-r border-line bg-surface px-5 pb-[18px] pt-[27px]',
          'max-[760px]:shadow-panel max-[760px]:transition-transform',
          open ? 'max-[760px]:translate-x-0' : 'max-[760px]:-translate-x-[105%]',
        )}
      >
        <div className="flex items-center justify-between px-[7px]">
          <Logo />
          <button
            aria-label="Tutup menu"
            className="hidden border-0 bg-transparent max-[760px]:block"
            onClick={() => setOpen(false)}
            type="button"
          >
            <Icon name="close" />
          </button>
        </div>

        <div className="mx-[10px] mb-[11px] mt-[36px] font-heading text-[8px] font-bold tracking-[0.14em] text-[#9aa69f]">
          {role === 'admin' ? 'ADMINISTRASI' : 'RUANG BELAJAR'}
        </div>

        <nav className="flex flex-col gap-[3px]">
          {items.map((item) => (
            <NavLink
              className={({ isActive }) =>
                cn(
                  'flex items-center gap-[11px] rounded-lg px-[12px] py-[11px] text-left text-[12px] font-semibold transition-colors',
                  isActive
                    ? 'bg-brand-soft font-bold text-brand'
                    : 'text-[#65736c] hover:bg-[#f5f8f6]',
                )
              }
              key={item.path}
              onClick={() => setOpen(false)}
              to={item.path}
            >
              <Icon name={item.icon} />
              {item.label}
            </NavLink>
          ))}
        </nav>

        {role !== 'admin' ? (
          <div className="mt-auto flex items-start gap-[10px] rounded-[9px] bg-[#f1f6f3] p-[13px] text-brand">
            <Icon name="eye" size={18} />
            <div>
              <b className="text-[10px]">Proses dicatat transparan</b>
              <p className="mb-0 mt-[3px] text-[9px] leading-[1.45] text-[#647c71]">
                Aktivitas yang direkam selalu dapat dilihat sebelum tugas
                dimulai.
              </p>
            </div>
          </div>
        ) : <div className="mt-auto" />}

        <div className="mt-[15px] flex items-center gap-[9px] border-t border-line px-[3px] pt-[15px]">
          <Avatar>{identityInitials}</Avatar>
          <div className="min-w-0 flex-1">
            <b className="block truncate text-[10px]">{user.name}</b>
            <span className="mt-[2px] block truncate text-[9px] text-muted">
              {roleLabel[user.role]}
            </span>
          </div>
          <button
            aria-label="Keluar"
            className="border-0 bg-transparent p-[5px] text-muted"
            onClick={handleLogout}
            type="button"
          >
            <Icon name="logout" size={18} />
          </button>
        </div>
      </aside>

      <div className="ml-[236px] min-h-screen max-[760px]:ml-0">
        <header className="hidden h-[60px] items-center justify-between border-b border-line bg-surface px-4 max-[760px]:flex">
          <button
            aria-label="Buka menu"
            className="border-0 bg-transparent"
            onClick={() => setOpen(true)}
            type="button"
          >
            <Icon name="menu" />
          </button>
          <Logo compact />
          <Avatar>{identityInitials}</Avatar>
        </header>

        <Outlet />
      </div>

      {open && (
        <button
          aria-label="Tutup menu"
          className="fixed inset-0 z-[15] hidden border-0 bg-[rgba(12,34,26,0.35)] max-[760px]:block"
          onClick={() => setOpen(false)}
          type="button"
        />
      )}
    </div>
  )
}
