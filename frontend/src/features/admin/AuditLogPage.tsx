import { Fragment, useEffect, useState } from 'react'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Page, PageHeader } from '../../components/app/Page'
import { ErrorState, LoadingState } from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type { AuditLogItem, AuditLogListResponse } from '../../lib/types'
import { useResource } from '../../lib/useResource'

const PAGE_LIMIT = 20

const ACTION_OPTIONS: Array<{ value: string; label: string }> = [
  { value: 'LOGIN_SUCCESS', label: 'Login berhasil' },
  { value: 'LOGIN_FAILED', label: 'Login gagal' },
  { value: 'PASSWORD_CHANGED', label: 'Ganti password' },
  { value: 'USER_CREATED', label: 'Buat akun' },
  { value: 'USER_UPDATED', label: 'Ubah akun' },
  { value: 'USER_STATUS_CHANGED', label: 'Ubah status akun' },
  { value: 'USER_PASSWORD_RESET', label: 'Reset password akun' },
  { value: 'USER_SUBJECT_CHANGED', label: 'Ubah mapel akun' },
  { value: 'CLASS_CREATED', label: 'Buat kelas' },
  { value: 'CLASS_UPDATED', label: 'Ubah kelas' },
  { value: 'CLASS_DELETED', label: 'Hapus kelas' },
  { value: 'STUDENT_ADDED', label: 'Tambah siswa ke kelas' },
  { value: 'STUDENT_REMOVED', label: 'Keluarkan siswa dari kelas' },
  { value: 'SUBJECT_CREATED', label: 'Buat mapel' },
  { value: 'SUBJECT_UPDATED', label: 'Ubah mapel' },
  { value: 'SUBJECT_DELETED', label: 'Hapus mapel' },
  { value: 'LINK_CREATED', label: 'Tautkan mapel' },
  { value: 'LINK_REMOVED', label: 'Lepas tautan mapel' },
  { value: 'USERS_IMPORTED', label: 'Impor akun' },
  { value: 'MEMBERSHIP_IMPORTED', label: 'Impor keanggotaan kelas' },
  { value: 'SETTINGS_UPDATED', label: 'Ubah pengaturan' },
  { value: 'CONNECTION_TESTED', label: 'Uji koneksi AI' },
]

const ACTION_LABELS: Record<string, string> = Object.fromEntries(
  ACTION_OPTIONS.map((option) => [option.value, option.label]),
)

const ROLE_LABELS: Record<string, string> = {
  admin: 'Admin',
  teacher: 'Guru',
  student: 'Siswa',
}

const TARGET_TYPES: Array<{ value: string; label: string }> = [
  { value: 'user', label: 'Pengguna' },
  { value: 'class', label: 'Kelas' },
  { value: 'subject', label: 'Mapel' },
  { value: 'class_subject', label: 'Kelas–Mapel' },
  { value: 'settings', label: 'Pengaturan' },
]

const TARGET_LABELS: Record<string, string> = Object.fromEntries(
  TARGET_TYPES.map((target) => [target.value, target.label]),
)

function formatTime(value: string): string {
  const date = new Date(value)
  return Number.isNaN(date.getTime())
    ? value
    : new Intl.DateTimeFormat('id-ID', {
        dateStyle: 'medium',
        timeStyle: 'medium',
      }).format(date)
}

function roleLabel(role: string | null): string {
  if (!role) return 'Tanpa peran'
  return ROLE_LABELS[role] ?? role
}

function targetLabel(item: AuditLogItem): string {
  if (!item.target_type && item.target_id == null) return '—'
  const type = item.target_type
    ? TARGET_LABELS[item.target_type] ?? item.target_type
    : 'Target'
  return item.target_id != null ? `${type} #${item.target_id}` : type
}

function prettyDetail(detail: unknown): string {
  if (detail == null) return '—'
  if (typeof detail === 'string') {
    try {
      return JSON.stringify(JSON.parse(detail), null, 2)
    } catch {
      return detail
    }
  }
  try {
    return JSON.stringify(detail, null, 2)
  } catch {
    return String(detail)
  }
}

export function AuditLogPage() {
  const [action, setAction] = useState('')
  const [actorRole, setActorRole] = useState('')
  const [targetType, setTargetType] = useState('')
  const [dateFrom, setDateFrom] = useState('')
  const [dateTo, setDateTo] = useState('')
  const [emailInput, setEmailInput] = useState('')
  const [actorEmail, setActorEmail] = useState('')
  const [page, setPage] = useState(1)
  const [expandedId, setExpandedId] = useState<number | null>(null)

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setActorEmail(emailInput.trim())
      setPage(1)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [emailInput])

  const params = new URLSearchParams()
  params.set('page', String(page))
  params.set('limit', String(PAGE_LIMIT))
  if (action) params.set('action', action)
  if (actorRole) params.set('actor_role', actorRole)
  if (actorEmail) params.set('actor_email', actorEmail)
  if (targetType) params.set('target_type', targetType)
  if (dateFrom) params.set('date_from', dateFrom)
  if (dateTo) params.set('date_to', dateTo)
  const queryKey = params.toString()

  const logs = useResource<AuditLogListResponse>(
    `${endpoints.admin.auditLogs}?${queryKey}`,
  )

  const total = logs.status === 'ready' ? logs.data.total : 0
  const currentPage = logs.status === 'ready' ? logs.data.page : page
  const currentLimit = logs.status === 'ready' ? logs.data.limit : PAGE_LIMIT
  const totalPages = Math.max(1, Math.ceil(total / currentLimit))
  const hasFilter = Boolean(
    action || actorRole || actorEmail || targetType || dateFrom || dateTo,
  )
  const rows = logs.status === 'ready' ? logs.data.items : []

  const resetFilters = () => {
    setAction('')
    setActorRole('')
    setTargetType('')
    setDateFrom('')
    setDateTo('')
    setEmailInput('')
    setActorEmail('')
    setPage(1)
    setExpandedId(null)
  }

  return (
    <Page>
      <PageHeader
        copy="Riwayat tindakan administrasi pada sistem."
        eyebrow="ADMINISTRASI"
        title="Log Audit"
      />

      <div className="-mt-[10px] mb-[17px] flex items-center gap-[7px] rounded-lg border border-[#d5e2db] bg-[#edf4f0] p-[10px_12px] text-[9px] text-[#557165]">
        <Icon name="info" size={16} />
        Jejak ini merekam siapa melakukan apa, bukan isi pekerjaan siswa.
      </div>

      <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
        <div className="flex flex-wrap items-end gap-[9px] p-[17px]">
          <label className="text-[8px] text-muted">
            Aksi
            <select
              aria-label="Filter aksi"
              className="mt-[4px] block rounded-[7px] border border-line bg-surface p-[9px] text-[9px] text-ink"
              onChange={(event) => {
                setAction(event.target.value)
                setPage(1)
              }}
              value={action}
            >
              <option value="">Semua aksi</option>
              {ACTION_OPTIONS.map((option) => (
                <option key={option.value} value={option.value}>
                  {option.label} ({option.value})
                </option>
              ))}
            </select>
          </label>

          <label className="text-[8px] text-muted">
            Peran pelaku
            <select
              aria-label="Filter peran pelaku"
              className="mt-[4px] block rounded-[7px] border border-line bg-surface p-[9px] text-[9px] text-ink"
              onChange={(event) => {
                setActorRole(event.target.value)
                setPage(1)
              }}
              value={actorRole}
            >
              <option value="">Semua peran</option>
              <option value="admin">Admin</option>
              <option value="teacher">Guru</option>
              <option value="student">Siswa</option>
            </select>
          </label>

          <label className="text-[8px] text-muted">
            Target
            <select
              aria-label="Filter target"
              className="mt-[4px] block rounded-[7px] border border-line bg-surface p-[9px] text-[9px] text-ink"
              onChange={(event) => {
                setTargetType(event.target.value)
                setPage(1)
              }}
              value={targetType}
            >
              <option value="">Semua target</option>
              {TARGET_TYPES.map((target) => (
                <option key={target.value} value={target.value}>
                  {target.label}
                </option>
              ))}
            </select>
          </label>

          <label className="text-[8px] text-muted">
            Dari
            <input
              aria-label="Tanggal mulai"
              className="mt-[4px] block rounded-[7px] border border-line bg-surface p-[8px] text-[9px]"
              max={dateTo || undefined}
              onChange={(event) => {
                setDateFrom(event.target.value)
                setPage(1)
              }}
              type="date"
              value={dateFrom}
            />
          </label>

          <label className="text-[8px] text-muted">
            Sampai
            <input
              aria-label="Tanggal akhir"
              className="mt-[4px] block rounded-[7px] border border-line bg-surface p-[8px] text-[9px]"
              min={dateFrom || undefined}
              onChange={(event) => {
                setDateTo(event.target.value)
                setPage(1)
              }}
              type="date"
              value={dateTo}
            />
          </label>

          <label className="flex min-w-[190px] flex-1 items-center gap-2 rounded-[7px] border border-line bg-surface px-[11px] text-muted">
            <Icon name="search" size={15} />
            <input
              aria-label="Cari email pelaku"
              className="h-[32px] w-full border-0 bg-transparent text-[9px] outline-none"
              onChange={(event) => setEmailInput(event.target.value)}
              placeholder="Cari email pelaku..."
              value={emailInput}
            />
          </label>

          <button
            className="inline-flex items-center gap-[5px] whitespace-nowrap rounded-[7px] border border-line bg-surface p-[8px_10px] text-[8px] font-bold text-brand disabled:cursor-not-allowed disabled:opacity-45"
            disabled={logs.status === 'loading'}
            onClick={logs.retry}
            type="button"
          >
            <Icon name="arrow" size={14} /> Muat ulang
          </button>

          {hasFilter ? (
            <button
              className="rounded-[7px] border border-line bg-surface p-[8px_10px] text-[8px] font-bold text-muted"
              onClick={resetFilters}
              type="button"
            >
              Reset filter
            </button>
          ) : null}
        </div>

        <div className="overflow-x-auto">
          {logs.status === 'loading' ? (
            <div className="flex min-h-[230px] items-center justify-center p-6">
              <LoadingState className="max-w-[320px]">Memuat log audit...</LoadingState>
            </div>
          ) : logs.status === 'error' ? (
            <div className="flex min-h-[230px] items-center justify-center p-6">
              <ErrorState
                action={
                  <Button onClick={logs.retry} variant="secondary">
                    Coba lagi
                  </Button>
                }
                className="w-full max-w-[320px]"
                title="Log audit gagal dimuat."
              >
                {logs.error}
              </ErrorState>
            </div>
          ) : logs.status === 'not_found' ? (
            <div className="flex min-h-[230px] items-center justify-center p-6">
              <ErrorState
                action={
                  <Button onClick={logs.retry} variant="secondary">
                    Coba lagi
                  </Button>
                }
                className="w-full max-w-[320px]"
                title="Log audit tidak ditemukan."
              >
                Data log audit tidak tersedia.
              </ErrorState>
            </div>
          ) : rows.length === 0 ? (
            <div className="flex min-h-[230px] flex-col items-center justify-center p-5 text-center text-muted">
              <b className="block text-[11px] text-ink">
                Tidak ada aktivitas pada rentang ini
              </b>
              <span className="mt-[3px] block text-[8px]">
                Ubah filter aksi, peran, tanggal, atau email lalu coba lagi.
              </span>
            </div>
          ) : (
            <table>
              <thead>
                <tr>
                  <th>Waktu server</th>
                  <th>Pelaku</th>
                  <th>Aksi</th>
                  <th>Target</th>
                  <th>Detail</th>
                </tr>
              </thead>
              <tbody>
                {rows.map((item) => {
                  const expanded = expandedId === item.id
                  const isLoginFailed = item.action === 'LOGIN_FAILED'
                  return (
                    <Fragment key={item.id}>
                      <tr
                        aria-expanded={expanded}
                        className={`cursor-pointer transition-colors hover:bg-[#f7f9f8] ${
                          expanded ? 'bg-[#f7f9f8]' : ''
                        }`}
                        onClick={() =>
                          setExpandedId(expanded ? null : item.id)
                        }
                        onKeyDown={(event) => {
                          if (event.key === 'Enter' || event.key === ' ') {
                            event.preventDefault()
                            setExpandedId(expanded ? null : item.id)
                          }
                        }}
                        tabIndex={0}
                      >
                        <td className="whitespace-nowrap">
                          <time dateTime={item.at}>{formatTime(item.at)}</time>
                        </td>
                        <td>
                          <b className="block text-[9px]">
                            {item.actor_email || 'Tidak dikenal'}
                          </b>
                          <small className="mt-[2px] block text-[8px] text-muted">
                            {roleLabel(item.actor_role)}
                          </small>
                        </td>
                        <td>
                          <Badge tone={isLoginFailed ? 'amber' : 'neutral'}>
                            {item.action}
                          </Badge>
                          <small className="mt-[3px] block text-[8px] text-muted">
                            {ACTION_LABELS[item.action] ?? 'Aksi lain'}
                          </small>
                        </td>
                        <td>{targetLabel(item)}</td>
                        <td>
                          <span className="inline-flex items-center gap-[4px] whitespace-nowrap text-[8px] font-bold text-brand">
                            {expanded ? 'Tutup' : 'Lihat detail'}
                            <span
                              className={`inline-flex transition-transform ${
                                expanded ? 'rotate-180' : ''
                              }`}
                            >
                              <Icon name="chevron" size={13} />
                            </span>
                          </span>
                        </td>
                      </tr>
                      {expanded ? (
                        <tr>
                          <td className="bg-[#f7f9f8] p-0" colSpan={5}>
                            <div className="border-t border-line p-[14px]">
                              <div className="mb-[6px] flex flex-wrap items-center justify-between gap-2">
                                <b className="text-[9px]">
                                  Detail JSON (read-only)
                                </b>
                                <span className="text-[8px] text-muted">
                                  ID {item.id}
                                  {item.target_id != null
                                    ? ` · target #${item.target_id}`
                                    : ''}
                                </span>
                              </div>
                              <pre className="m-0 max-h-[280px] overflow-auto rounded-lg border border-line bg-surface p-[10px] text-[8px] leading-[1.5]">
                                {prettyDetail(item.detail)}
                              </pre>
                            </div>
                          </td>
                        </tr>
                      ) : null}
                    </Fragment>
                  )
                })}
              </tbody>
            </table>
          )}
        </div>

        {logs.status === 'ready' && rows.length > 0 ? (
          <div className="flex flex-wrap items-center justify-between gap-2 border-t border-line bg-[#f6f8f7] p-[10px_15px] text-[8px] text-muted">
            <span>
              Menampilkan {rows.length} dari {total} aktivitas
            </span>
            <div className="flex items-center gap-2">
              <Button
                disabled={currentPage <= 1 || logs.status === 'loading'}
                onClick={() => setPage((value) => Math.max(1, value - 1))}
                variant="secondary"
              >
                Sebelumnya
              </Button>
              <Badge>
                {currentPage} / {totalPages}
              </Badge>
              <Button
                disabled={currentPage >= totalPages}
                onClick={() => setPage((value) => value + 1)}
                variant="secondary"
              >
                Berikutnya
              </Button>
            </div>
          </div>
        ) : null}
      </section>
    </Page>
  )
}