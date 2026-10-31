import { useState } from 'react'
import { api, errorMessage } from '../../lib/api'
import { endpoints } from '../../lib/endpoints'
import type { PingData } from '../../lib/types'
import { Icon } from './Icon'

type CheckState = 'idle' | 'loading' | 'success' | 'error'

/**
 * Tombol uji koneksi ke GET /ping.
 * Menampilkan keadaan kosong (belum diuji), memuat, berhasil, dan gagal + coba lagi.
 */
export function ConnectionCheck() {
  const [state, setState] = useState<CheckState>('idle')
  const [message, setMessage] = useState('')

  const check = async () => {
    setState('loading')
    setMessage('Menghubungi server...')

    try {
      const data = await api.get<PingData>(endpoints.ping)
      setState('success')
      setMessage(`Server aktif${data?.status ? ` (${data.status})` : ''}.`)
    } catch (error) {
      setState('error')
      setMessage(errorMessage(error))
    }
  }

  return (
    <div className="mt-[14px] rounded-lg border border-line bg-[#f8faf9] p-[10px] text-[9px]">
      <div className="flex items-center justify-between gap-[10px]">
        <span className="text-[8px] font-bold uppercase tracking-[0.06em] text-muted">
          Koneksi server
        </span>
        <button
          className="inline-flex min-h-[27px] cursor-pointer items-center gap-[5px] rounded-[6px] border border-line bg-surface px-[9px] font-bold text-brand transition hover:border-[#b9c9c1] disabled:cursor-not-allowed disabled:opacity-60"
          disabled={state === 'loading'}
          onClick={() => {
            void check()
          }}
          type="button"
        >
          {state === 'loading'
            ? 'Menguji...'
            : state === 'error'
              ? 'Coba lagi'
              : 'Uji koneksi'}
        </button>
      </div>

      <p
        className={
          state === 'error'
            ? 'mb-0 mt-[7px] flex items-start gap-[5px] leading-[1.5] text-[#8b4f5c]'
            : state === 'success'
              ? 'mb-0 mt-[7px] flex items-start gap-[5px] leading-[1.5] text-brand'
              : 'mb-0 mt-[7px] flex items-start gap-[5px] leading-[1.5] text-muted'
        }
        role="status"
      >
        {state === 'loading' ? (
          <i className="mt-[2px] h-[10px] w-[10px] shrink-0 animate-spin rounded-full border-2 border-line border-t-brand" />
        ) : (
          <Icon
            name={state === 'success' ? 'check' : state === 'error' ? 'info' : 'clock'}
            size={12}
          />
        )}
        <span>{state === 'idle' ? 'Belum diuji.' : message}</span>
      </p>
    </div>
  )
}
