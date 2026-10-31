import { useState } from 'react'
import { Navigate, useNavigate, useSearchParams } from 'react-router-dom'
import { roleHome } from '../../app/nav'
import { Button } from '../../components/app/Button'
import { ConnectionCheck } from '../../components/app/ConnectionCheck'
import { Icon } from '../../components/app/Icon'
import { Logo } from '../../components/app/Logo'
import { useAuth } from '../../context/auth-context'
import { api, errorMessage } from '../../lib/api'
import { endpoints } from '../../lib/endpoints'
import type { LoginResponse } from '../../lib/types'

export function LoginPage() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const { status, role, mustChangePassword, enter } = useAuth()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [forgot, setForgot] = useState(false)
  const sessionEnded = searchParams.get('sesi') === 'berakhir'

  if (status === 'loading') {
    return (
      <div className="flex min-h-screen items-center justify-center text-sm text-muted" role="status">
        Memuat sesi...
      </div>
    )
  }
  if (status === 'authenticated') {
    if (mustChangePassword) return <Navigate replace to="/ganti-password" />
    if (role) return <Navigate replace to={roleHome[role]} />
  }

  const submit = async () => {
    setSubmitting(true)
    setError('')
    try {
      const response = await api.post<LoginResponse>(
        endpoints.auth.login,
        { email, password },
        { redirectOn401: false },
      )
      enter(response)
      if (response.must_change_password) {
        navigate('/ganti-password', { replace: true })
      } else {
        navigate(roleHome[response.user.role], { replace: true })
      }
    } catch (requestError) {
      setError(errorMessage(requestError))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="grid min-h-screen grid-cols-[1.05fr_0.95fr] max-[760px]:block">
      <section className="relative flex flex-col justify-between overflow-hidden bg-dark px-[clamp(40px,6vw,90px)] py-10 text-white max-[760px]:hidden">
        <div className="pointer-events-none absolute -right-[150px] -top-[130px] h-[420px] w-[420px] rounded-full border border-[rgba(255,255,255,0.08)]" />
        <div className="pointer-events-none absolute -right-[80px] -top-[60px] h-[280px] w-[280px] rounded-full border border-[rgba(255,255,255,0.08)]" />
        <div className="relative z-[1]">
          <Logo translucent />
        </div>
        <div className="relative z-[1] max-w-[530px]">
          <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-[#b9d2c8]">
            TUGAS TERTULIS DIGITAL
          </span>
          <h1 className="my-[14px] mb-5 font-heading text-[clamp(42px,5vw,68px)] leading-[1.03] tracking-[-0.055em]">
            Melihat bagaimana jawaban dibuat.
          </h1>
          <p className="max-w-[480px] text-[15px] leading-[1.7] text-[#bbcec7]">
            Ruang mengerjakan tugas yang mencatat proses penulisan secara
            transparan dan memberi guru konteks untuk menilai.
          </p>
          <div className="mt-[36px] rounded-[12px] border border-[rgba(255,255,255,0.1)] bg-[rgba(255,255,255,0.06)] px-5 py-[10px]">
            {[
              ['clipboard', 'Teks diketik', '14:21:08'],
              ['plus', '37 karakter ditempel', '14:24:31'],
              ['eye', 'Kembali ke halaman tugas', '14:26:02'],
            ].map(([icon, label, time], index) => (
              <div
                className={
                  index === 2
                    ? 'flex items-center gap-[13px] py-[13px] text-[#a9c8bc]'
                    : 'flex items-center gap-[13px] border-b border-[rgba(255,255,255,0.08)] py-[13px] text-[#a9c8bc]'
                }
                key={label}
              >
                <Icon name={icon} size={18} />
                <span>
                  <b className="block text-[11px] text-white">{label}</b>
                  <small className="mt-[2px] block text-[9px] text-[#87a99d]">
                    {time}
                  </small>
                </span>
              </div>
            ))}
          </div>
        </div>
        <small className="text-[10px] text-[#9eb9af]">
          LearnTrace · Melihat bagaimana jawaban dibuat
        </small>
      </section>

      <section className="flex items-center justify-center bg-surface p-[35px] max-[760px]:min-h-screen max-[760px]:p-[25px]">
        <form
          className="w-full max-w-[440px]"
          onSubmit={(event) => {
            event.preventDefault()
            void submit()
          }}
        >
          <div className="mb-[55px] hidden max-[760px]:block">
            <Logo />
          </div>
          <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
            AKSES PENGGUNA
          </span>
          <h2 className="my-[7px] font-heading text-[30px] tracking-[-0.04em]">
            Masuk ke LearnTrace
          </h2>
          <p className="mb-[30px] text-[13px] text-muted">
            Masukkan akun yang dibuat oleh Admin.
          </p>

          <div className="flex flex-col gap-[13px]">
            <label className="block text-[10px] font-bold">
              Email
              <input
                autoComplete="email"
                className="mt-[6px] block w-full rounded-lg border border-line p-[11px] outline-none focus:border-brand focus:ring-[3px] focus:ring-[rgba(23,107,74,0.08)]"
                onChange={(event) => {
                  setEmail(event.target.value)
                  setError('')
                }}
                placeholder="nama@learntrace.test"
                required
                type="email"
                value={email}
              />
            </label>
            <label className="block text-[10px] font-bold">
              Password
              <input
                autoComplete="current-password"
                className="mt-[6px] block w-full rounded-lg border border-line p-[11px] outline-none focus:border-brand focus:ring-[3px] focus:ring-[rgba(23,107,74,0.08)]"
                onChange={(event) => {
                  setPassword(event.target.value)
                  setError('')
                }}
                placeholder="Masukkan password"
                required
                type="password"
                value={password}
              />
            </label>
          </div>

          <button
            className="ml-auto mt-[10px] block border-0 bg-transparent p-0 text-[9px] font-bold text-brand"
            onClick={() => setForgot((value) => !value)}
            type="button"
          >
            Lupa password?
          </button>

          {forgot && (
            <div className="mt-[22px] flex items-start gap-[9px] rounded-lg bg-[#f4f7f5] p-[12px] text-[10px] leading-[1.5] text-muted">
              <Icon name="info" size={17} />
              <span>Hubungi Admin untuk mereset password.</span>
            </div>
          )}

          {error && (
            <div className="mt-[10px] flex items-center gap-[7px] rounded-[7px] border border-[#ecd3d8] bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]">
              <Icon name="info" size={17} />
              {error}
            </div>
          )}

          {sessionEnded && !error && (
            <div
              className="mt-[10px] flex items-center gap-[7px] rounded-[7px] border border-[#d5e2db] bg-[#edf4f0] p-[10px] text-[9px] text-[#557165]"
              role="status"
            >
              <Icon name="info" size={17} />
              Sesi berakhir, silakan masuk lagi
            </div>
          )}

          <Button className="mt-5 w-full" disabled={submitting} type="submit">
            Masuk <Icon name="arrow" size={17} />
          </Button>

          <ConnectionCheck />
        </form>
      </section>
    </div>
  )
}
