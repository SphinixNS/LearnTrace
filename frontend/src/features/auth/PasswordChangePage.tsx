import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { roleHome } from '../../app/nav'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Logo } from '../../components/app/Logo'
import { useAuth } from '../../context/auth-context'

export function PasswordChangePage() {
  const { role, finishPasswordChange } = useAuth()
  const navigate = useNavigate()
  const [oldPassword, setOldPassword] = useState(
    role === 'teacher' ? 'GuruBaru1' : 'Siswa123',
  )
  const [nextPassword, setNextPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [error, setError] = useState('')

  const finish = () => {
    finishPasswordChange()
    if (role) navigate(roleHome[role])
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-page p-5">
      <div className="w-full max-w-[460px] rounded-[14px] border border-line bg-surface p-8 shadow-panel">
        <div className="mb-[45px]">
          <Logo />
        </div>
        <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
          LOGIN PERTAMA
        </span>
        <h1 className="my-[5px] mb-2 font-heading text-[26px]">Ganti password</h1>
        <p className="mb-[22px] text-[10px] leading-[1.55] text-muted">
          Untuk keamanan akun, buat password baru sebelum melanjutkan.
        </p>
        <form
          className="flex flex-col gap-3"
          onSubmit={(event) => {
            event.preventDefault()
            if (nextPassword.length < 8)
              setError('Password baru minimal 8 karakter.')
            else if (nextPassword !== confirm)
              setError('Konfirmasi password belum sama.')
            else finish()
          }}
        >
          <label className="block text-[10px] font-bold">
            Password lama
            <input
              className="mt-[6px] block w-full rounded-lg border border-line p-[11px] outline-none focus:border-brand focus:ring-[3px] focus:ring-[rgba(23,107,74,0.08)]"
              onChange={(event) => setOldPassword(event.target.value)}
              type="password"
              value={oldPassword}
            />
          </label>
          <label className="block text-[10px] font-bold">
            Password baru
            <input
              className="mt-[6px] block w-full rounded-lg border border-line p-[11px] outline-none focus:border-brand focus:ring-[3px] focus:ring-[rgba(23,107,74,0.08)]"
              onChange={(event) => {
                setNextPassword(event.target.value)
                setError('')
              }}
              placeholder="Minimal 8 karakter"
              type="password"
              value={nextPassword}
            />
          </label>
          <label className="block text-[10px] font-bold">
            Konfirmasi password
            <input
              className="mt-[6px] block w-full rounded-lg border border-line p-[11px] outline-none focus:border-brand focus:ring-[3px] focus:ring-[rgba(23,107,74,0.08)]"
              onChange={(event) => {
                setConfirm(event.target.value)
                setError('')
              }}
              type="password"
              value={confirm}
            />
          </label>
          <div className="flex items-center gap-[5px] text-[8px] text-brand">
            <Icon name="check" size={15} /> Minimal 8 karakter
          </div>
          {error && (
            <div className="flex items-center gap-[7px] rounded-[7px] border border-[#ecd3d8] bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]">
              {error}
            </div>
          )}
          <Button className="mt-[6px] w-full" type="submit">
            Simpan password dan lanjutkan
          </Button>
        </form>
      </div>
    </div>
  )
}
