import { useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { roleHome, roleProfile } from '../../app/nav'
import { paths } from '../../app/paths'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Logo } from '../../components/app/Logo'
import { useAuth } from '../../context/auth-context'
import { ApiError, api, errorMessage } from '../../lib/api'
import { endpoints } from '../../lib/endpoints'
import type { LoginResponse } from '../../lib/types'

type ChangePasswordResponse = {
  must_change_password: boolean
}

function passwordErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === 'INVALID_OLD_PASSWORD') {
      return 'Password lama salah. Periksa kembali.'
    }
    if (error.code === 'PASSWORD_TOO_SHORT') {
      return 'Password baru minimal 8 karakter.'
    }
    if (error.code === 'PASSWORD_MISMATCH') {
      return 'Konfirmasi password belum sama.'
    }
    if (error.code === 'PASSWORD_SAME_AS_OLD') {
      return 'Password baru tidak boleh sama dengan password lama.'
    }
  }
  return errorMessage(error)
}

export function PasswordChangePage() {
  const { user, role, mustChangePassword, enter, finishPasswordChange, logout } =
    useAuth()
  const navigate = useNavigate()
  const [oldPassword, setOldPassword] = useState('')
  const [nextPassword, setNextPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const submittingRef = useRef(false)

  const submit = async () => {
    if (submittingRef.current) return

    setError('')

    if (!oldPassword) {
      setError('Password lama wajib diisi.')
      return
    }
    if (Array.from(nextPassword).length < 8) {
      setError('Password baru minimal 8 karakter.')
      return
    }
    if (nextPassword === oldPassword) {
      setError('Password baru tidak boleh sama dengan password lama.')
      return
    }
    if (nextPassword !== confirm) {
      setError('Konfirmasi password belum sama.')
      return
    }

    submittingRef.current = true
    setSubmitting(true)
    try {
      await api.post<ChangePasswordResponse>(
        endpoints.auth.changePassword,
        {
          old_password: oldPassword,
          new_password: nextPassword,
          new_password_confirmation: confirm,
        },
        { redirectOn401: false },
      )

      if (user?.email) {
        try {
          const response = await api.post<LoginResponse>(
            endpoints.auth.login,
            { email: user.email, password: nextPassword },
            { redirectOn401: false },
          )
          enter(response)
          window.location.replace(roleHome[response.user.role])
          return
        } catch {}
      }

      finishPasswordChange()
      navigate(paths.login, { replace: true })
    } catch (requestError) {
      const canRecover =
        requestError instanceof ApiError &&
        (requestError.code === 'INVALID_OLD_PASSWORD' || requestError.status === 401)

      if (canRecover && user?.email && nextPassword) {
        try {
          const response = await api.post<LoginResponse>(
            endpoints.auth.login,
            { email: user.email, password: nextPassword },
            { redirectOn401: false },
          )
          enter(response)
          window.location.replace(roleHome[response.user.role])
          return
        } catch {}
      }

      if (requestError instanceof ApiError && requestError.status === 401) {
        finishPasswordChange()
        navigate(paths.login, { replace: true })
        return
      }

      setError(passwordErrorMessage(requestError))
    } finally {
      submittingRef.current = false
      setSubmitting(false)
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-page p-5">
      <div className="w-full max-w-[460px] rounded-[14px] border border-line bg-surface p-8 shadow-panel">
        <div className="mb-[45px]">
          <Logo />
        </div>
        <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
          {mustChangePassword ? 'LOGIN PERTAMA' : 'KEAMANAN AKUN'}
        </span>
        <h1 className="my-[5px] mb-2 font-heading text-[26px]">Ganti password</h1>
        <p className="mb-[22px] text-[10px] leading-[1.55] text-muted">
          {mustChangePassword
            ? 'Untuk keamanan akun, buat password baru sebelum melanjutkan.'
            : 'Masukkan password lama, lalu buat password baru untuk akunmu.'}
        </p>
        <form
          className="flex flex-col gap-3"
          onSubmit={(event) => {
            event.preventDefault()
            void submit()
          }}
        >
          <label className="block text-[10px] font-bold">
            Password lama
            <input
              autoComplete="current-password"
              className="mt-[6px] block w-full rounded-lg border border-line p-[11px] outline-none focus:border-brand focus:ring-[3px] focus:ring-[rgba(23,107,74,0.08)]"
              disabled={submitting}
              onChange={(event) => {
                setOldPassword(event.target.value)
                setError('')
              }}
              required
              type="password"
              value={oldPassword}
            />
          </label>
          <label className="block text-[10px] font-bold">
            Password baru
            <input
              autoComplete="new-password"
              className="mt-[6px] block w-full rounded-lg border border-line p-[11px] outline-none focus:border-brand focus:ring-[3px] focus:ring-[rgba(23,107,74,0.08)]"
              disabled={submitting}
              onChange={(event) => {
                setNextPassword(event.target.value)
                setError('')
              }}
              placeholder="Minimal 8 karakter"
              required
              type="password"
              value={nextPassword}
            />
          </label>
          <label className="block text-[10px] font-bold">
            Konfirmasi password
            <input
              autoComplete="new-password"
              className="mt-[6px] block w-full rounded-lg border border-line p-[11px] outline-none focus:border-brand focus:ring-[3px] focus:ring-[rgba(23,107,74,0.08)]"
              disabled={submitting}
              onChange={(event) => {
                setConfirm(event.target.value)
                setError('')
              }}
              required
              type="password"
              value={confirm}
            />
          </label>
          <div className="flex items-center gap-[5px] text-[8px] text-brand">
            <Icon name="check" size={15} /> Minimal 8 karakter, berbeda dari password lama
          </div>
          {error && (
            <div
              className="flex items-center gap-[7px] rounded-[7px] border border-[#ecd3d8] bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
              role="alert"
            >
              {error}
            </div>
          )}
          <Button className="mt-[6px] w-full" disabled={submitting} type="submit">
            {submitting ? 'Menyimpan...' : 'Simpan password dan lanjutkan'}
          </Button>
          {!mustChangePassword && role ? (
            <Button
              className="w-full"
              disabled={submitting}
              onClick={() => navigate(roleProfile[role])}
              variant="secondary"
            >
              Batal
            </Button>
          ) : (
            <Button
              className="w-full"
              disabled={submitting}
              onClick={() => {
                logout()
                navigate(paths.login, { replace: true })
              }}
              variant="secondary"
            >
              Kembali ke login
            </Button>
          )}
        </form>
      </div>
    </div>
  )
}