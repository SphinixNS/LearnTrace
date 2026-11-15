import { useEffect, useState, type FormEvent } from 'react'
import { Avatar } from '../../components/app/Avatar'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Modal } from '../../components/app/Modal'
import { Page, PageHeader } from '../../components/app/Page'
import { ErrorState, LoadingState } from '../../components/app/states'
import { ApiError, api, errorMessage } from '../../lib/api'
import { downloadCsv } from '../../lib/csv'
import { endpoints } from '../../lib/endpoints'
import type {
  AdminUserListItem,
  AdminUserOptions,
  AdminUserRole,
  CreateAdminUserInput,
  ImportFailedRow,
  ImportUsersResult,
  Paginated,
  ResetAdminPasswordResponse,
  UpdateAdminUserInput,
} from '../../lib/types'
import { useResource } from '../../lib/useResource'

const PAGE_LIMIT = 20

const roleLabels: Record<AdminUserRole, string> = {
  teacher: 'Guru',
  student: 'Siswa',
}

type StatusFilter = '' | 'active' | 'inactive'

type Notice = {
  tone: 'success' | 'error'
  message: string
}

function initials(name: string) {
  return name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? '')
    .join('')
}

const TEMP_PASSWORD_ALPHABET =
  'abcdefghjkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789'

// Password sementara dibuat otomatis supaya admin tidak perlu mengarang sendiri.
// Nilainya tetap dikirim lewat POST /admin/users dan hanya ditampilkan sekali.
function generateTemporaryPassword(length = 12) {
  const values = new Uint32Array(length)
  if (
    typeof crypto !== 'undefined' &&
    typeof crypto.getRandomValues === 'function'
  ) {
    crypto.getRandomValues(values)
  } else {
    for (let index = 0; index < length; index += 1) {
      values[index] = Math.floor(Math.random() * 0xffffffff)
    }
  }

  return Array.from(
    values,
    (value) => TEMP_PASSWORD_ALPHABET[value % TEMP_PASSWORD_ALPHABET.length],
  ).join('')
}

function adminUserErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.code) {
      case 'EMAIL_ALREADY_USED':
        return 'Email sudah dipakai akun lain. Gunakan email yang berbeda.'
      case 'ROLE_NOT_ALLOWED':
        return 'Peran akun hanya boleh Guru atau Siswa.'
      case 'CLASS_REQUIRED':
        return 'Siswa wajib memiliki kelas.'
      case 'SUBJECT_REQUIRED':
        return 'Guru wajib memiliki mapel.'
      case 'CLASS_NOT_FOUND':
        return 'Kelas yang dipilih tidak ditemukan.'
      case 'SUBJECT_NOT_FOUND':
        return 'Mapel yang dipilih tidak ditemukan.'
      case 'TEACHER_SUBJECT_IN_USE':
        return 'Guru masih terhubung ke kelas lewat mapel lama. Lepaskan guru dari kelas terkait terlebih dahulu.'
      case 'USER_NOT_FOUND':
        return 'Pengguna tidak ditemukan. Muat ulang daftar pengguna.'
      case 'VALIDATION_ERROR':
        return error.message || 'Periksa kembali isian formulir.'
      case 'INTERNAL_SERVER_ERROR':
        return 'Terjadi kesalahan di server. Coba lagi beberapa saat lagi.'
      default:
        return error.message
    }
  }

  return errorMessage(error)
}

async function copyToClipboard(text: string): Promise<boolean> {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
      return true
    }
  } catch {
    // Browser bisa menolak clipboard API; gunakan cara cadangan di bawah.
  }

  try {
    const textarea = document.createElement('textarea')
    textarea.value = text
    textarea.setAttribute('readonly', '')
    textarea.style.position = 'fixed'
    textarea.style.opacity = '0'
    textarea.style.pointerEvents = 'none'
    document.body.appendChild(textarea)
    textarea.focus()
    textarea.select()
    textarea.setSelectionRange(0, text.length)
    const copied = document.execCommand('copy')
    textarea.remove()
    return copied
  } catch {
    return false
  }
}

export function AdminUsersPage() {
  const [searchInput, setSearchInput] = useState('')
  const [search, setSearch] = useState('')
  const [roleFilter, setRoleFilter] = useState<'' | AdminUserRole>('')
  const [statusFilter, setStatusFilter] = useState<StatusFilter>('')
  const [page, setPage] = useState(1)
  const [modal, setModal] = useState<'add' | 'edit' | 'import' | null>(null)
  const [editUserId, setEditUserId] = useState<number | null>(null)
  const [actingUserId, setActingUserId] = useState<number | null>(null)
  const [notice, setNotice] = useState<Notice | null>(null)
  const [importResult, setImportResult] = useState<ImportUsersResult | null>(null)
  const [passwordResult, setPasswordResult] = useState<{
    title: string
    password: string
    email: string
  } | null>(null)

  const params = new URLSearchParams()
  params.set('page', String(page))
  params.set('limit', String(PAGE_LIMIT))
  if (search) params.set('search', search)
  if (roleFilter) params.set('role', roleFilter)
  if (statusFilter) params.set('status', statusFilter)

  const listResource = useResource<Paginated<AdminUserListItem>>(
    `${endpoints.admin.users}?${params.toString()}`,
  )

  const listTotal =
    listResource.status === 'ready' ? listResource.data.total : null
  const totalPages = Math.max(1, Math.ceil((listTotal ?? 0) / PAGE_LIMIT))
  const hasFilter = Boolean(search || roleFilter || statusFilter)

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setSearch(searchInput.trim())
      setPage(1)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [searchInput])

  useEffect(() => {
    if (!notice) return
    const timer = window.setTimeout(
      () => setNotice(null),
      notice.tone === 'error' ? 7000 : 3500,
    )
    return () => window.clearTimeout(timer)
  }, [notice])

  const openAddModal = () => {
    setEditUserId(null)
    setModal('add')
  }

  const handleUsersImported = (result: ImportUsersResult) => {
    setModal(null)
    setImportResult(result)
    listResource.retry()
  }

  const openEditModal = (user: AdminUserListItem) => {
    setEditUserId(user.id)
    setModal('edit')
  }

  const closeUserModal = () => {
    setModal(null)
    setEditUserId(null)
  }

  const handleUserSaved = (
    saved: AdminUserListItem,
    initialPassword?: string,
  ) => {
    closeUserModal()
    listResource.retry()

    if (initialPassword !== undefined) {
      setPasswordResult({
        title: 'Akun berhasil dibuat',
        password: initialPassword,
        email: saved.email,
      })
      return
    }

    setNotice({
      tone: 'success',
      message: `Data ${saved.name} berhasil diperbarui.`,
    })
  }

  const toggleUserStatus = async (user: AdminUserListItem) => {
    setActingUserId(user.id)
    setNotice(null)

    try {
      const updated = await api.patch<AdminUserListItem>(
        endpoints.admin.userStatus(user.id),
        { is_active: !user.is_active },
      )
      listResource.retry()
      setNotice({
        tone: 'success',
        message: `Akun ${updated.name} berhasil ${
          updated.is_active ? 'diaktifkan' : 'dinonaktifkan'
        }.`,
      })
    } catch (error) {
      setNotice({ tone: 'error', message: adminUserErrorMessage(error) })
    } finally {
      setActingUserId(null)
    }
  }

  const resetUserPassword = async (user: AdminUserListItem) => {
    setActingUserId(user.id)
    setNotice(null)

    try {
      const result = await api.post<ResetAdminPasswordResponse>(
        endpoints.admin.userResetPassword(user.id),
      )
      listResource.retry()
      setPasswordResult({
        title: 'Password berhasil direset',
        password: result.temporary_password,
        email: user.email,
      })
    } catch (error) {
      setNotice({ tone: 'error', message: adminUserErrorMessage(error) })
    } finally {
      setActingUserId(null)
    }
  }

  const items = listResource.status === 'ready' ? listResource.data.items : []
  const total = listResource.status === 'ready' ? listResource.data.total : 0

  return (
    <Page>
      <PageHeader
        action={
          <div className="flex gap-2 max-[760px]:flex-wrap">
            <Button onClick={() => setModal('import')} variant="secondary">
              Impor CSV
            </Button>
            <Button onClick={openAddModal}>
              <Icon name="plus" size={16} /> Tambah Pengguna
            </Button>
          </div>
        }
        copy="Admin membuat dan mengelola seluruh akun."
        eyebrow="ADMINISTRASI"
        title="Pengguna"
      />

      {notice ? (
        notice.tone === 'error' ? (
          <ErrorState compact title="Aksi gagal.">
            {notice.message}
          </ErrorState>
        ) : (
          <div
            className="mb-[13px] flex items-center gap-2 rounded-lg border border-[#c9e1d5] bg-brand-soft px-[12px] py-[10px] text-[9px] text-brand"
            role="status"
          >
            <Icon name="check" size={16} />
            {notice.message}
          </div>
        )
      ) : null}

      <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
        <div className="flex items-center gap-[9px] p-[17px] max-[760px]:flex-col max-[760px]:items-stretch">
          <label className="flex w-full items-center gap-2 rounded-lg border border-line bg-surface px-[11px] text-muted">
            <Icon name="search" size={17} />
            <input
              aria-label="Cari nama atau email"
              className="h-[30px] w-full border-0 bg-transparent text-[9px] outline-none"
              onChange={(event) => setSearchInput(event.target.value)}
              placeholder="Cari nama atau email..."
              value={searchInput}
            />
          </label>
          <select
            aria-label="Filter peran"
            className="rounded-[7px] border border-line bg-surface p-[9px] text-[9px]"
            onChange={(event) => {
              setRoleFilter(event.target.value as '' | AdminUserRole)
              setPage(1)
            }}
            value={roleFilter}
          >
            <option value="">Semua peran</option>
            <option value="teacher">Guru</option>
            <option value="student">Siswa</option>
          </select>
          <select
            aria-label="Filter status"
            className="rounded-[7px] border border-line bg-surface p-[9px] text-[9px]"
            onChange={(event) => {
              setStatusFilter(event.target.value as StatusFilter)
              setPage(1)
            }}
            value={statusFilter}
          >
            <option value="">Semua status</option>
            <option value="active">Aktif</option>
            <option value="inactive">Nonaktif</option>
          </select>
          <button
            className="inline-flex items-center gap-[5px] whitespace-nowrap rounded-[7px] border border-line bg-surface p-[8px_10px] text-[8px] font-bold text-brand disabled:cursor-not-allowed disabled:opacity-45"
            disabled={listResource.status === 'loading'}
            onClick={listResource.retry}
            type="button"
          >
            <Icon name="arrow" size={14} /> Muat ulang
          </button>
        </div>

        <div className="overflow-x-auto">
          {listResource.status === 'loading' ? (
            <div className="flex min-h-[230px] items-center justify-center p-6">
              <LoadingState className="max-w-[320px]">
                Memuat pengguna...
              </LoadingState>
            </div>
          ) : listResource.status === 'error' ||
            listResource.status === 'not_found' ? (
            <div className="flex min-h-[230px] items-center justify-center p-6">
              <ErrorState
                action={
                  <Button onClick={listResource.retry} variant="secondary">
                    Coba lagi
                  </Button>
                }
                className="w-full max-w-[320px]"
                title="Data pengguna gagal dimuat."
              >
                {listResource.status === 'error'
                  ? listResource.error
                  : 'Data pengguna tidak ditemukan.'}
              </ErrorState>
            </div>
          ) : items.length ? (
            <table>
              <thead>
                <tr>
                  <th>Nama</th>
                  <th>Email</th>
                  <th>Peran</th>
                  <th>Kelas atau Mapel</th>
                  <th>Status</th>
                  <th>Aksi</th>
                </tr>
              </thead>
              <tbody>
                {items.map((user) => (
                  <tr key={user.id}>
                    <td>
                      <div className="flex items-center gap-2">
                        <Avatar>{initials(user.name)}</Avatar>
                        <b className="text-[10px]">{user.name}</b>
                      </div>
                    </td>
                    <td>{user.email}</td>
                    <td>{roleLabels[user.role]}</td>
                    <td>
                      {user.role === 'student'
                        ? user.class_name ?? '-'
                        : user.subject_name ?? '-'}
                    </td>
                    <td>
                      <Badge tone={user.is_active ? 'green' : 'neutral'}>
                        {user.is_active ? 'Aktif' : 'Nonaktif'}
                      </Badge>
                    </td>
                    <td>
                      <div className="flex items-center gap-[9px]">
                        <button
                          className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-brand disabled:cursor-not-allowed disabled:opacity-45"
                          disabled={actingUserId !== null}
                          onClick={() => openEditModal(user)}
                          type="button"
                        >
                          Ubah
                        </button>
                        <button
                          className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-brand disabled:cursor-not-allowed disabled:opacity-45"
                          disabled={actingUserId !== null}
                          onClick={() => void resetUserPassword(user)}
                          type="button"
                        >
                          Reset password
                        </button>
                        <button
                          className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-muted disabled:cursor-not-allowed disabled:opacity-45"
                          disabled={actingUserId !== null}
                          onClick={() => void toggleUserStatus(user)}
                          type="button"
                        >
                          {actingUserId === user.id
                            ? 'Memproses...'
                            : user.is_active
                              ? 'Nonaktifkan'
                              : 'Aktifkan'}
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          ) : (
            <div className="flex min-h-[230px] flex-col items-center justify-center p-5 text-center text-muted">
              <Icon name={hasFilter ? 'search' : 'user'} size={24} />
              <b className="mt-2 block text-[11px] text-ink">
                {hasFilter ? 'Pengguna tidak ditemukan' : 'Belum ada pengguna'}
              </b>
              <span className="mt-[3px] block text-[8px]">
                {hasFilter
                  ? 'Ubah pencarian atau filter yang dipilih.'
                  : 'Tambahkan akun guru atau siswa pertama.'}
              </span>
              {!hasFilter ? (
                <Button className="mt-3" onClick={openAddModal} variant="secondary">
                  <Icon name="plus" size={15} /> Tambah Pengguna
                </Button>
              ) : null}
            </div>
          )}
        </div>

        <div className="flex items-center gap-[6px] border-t border-line bg-[#f6f8f7] p-[10px_15px] text-[8px] text-muted">
          <Icon name="info" size={15} /> Akun dinonaktifkan, bukan dihapus, agar
          nilai dan riwayat tetap utuh.
        </div>

        {listResource.status === 'ready' ? (
          <div className="flex items-center justify-end gap-[14px] p-[13px]">
            <button
              className="rounded-[6px] border border-line bg-surface p-[6px_9px] text-[8px] disabled:opacity-45"
              disabled={page <= 1}
              onClick={() => setPage((value) => Math.max(1, value - 1))}
              type="button"
            >
              Sebelumnya
            </button>
            <span className="text-[8px] text-muted">
              Halaman {page} dari {totalPages} · {total} pengguna
            </span>
            <button
              className="rounded-[6px] border border-line bg-surface p-[6px_9px] text-[8px] disabled:opacity-45"
              disabled={page >= totalPages}
              onClick={() => setPage((value) => value + 1)}
              type="button"
            >
              Berikutnya
            </button>
          </div>
        ) : null}
      </section>

      {modal === 'add' ? (
        <UserFormModal key="add" mode="add" onClose={closeUserModal} onSaved={handleUserSaved} />
      ) : null}

      {modal === 'edit' && editUserId !== null ? (
        <UserFormModal
          key={`edit-${editUserId}`}
          mode="edit"
          onClose={closeUserModal}
          onSaved={handleUserSaved}
          userId={editUserId}
        />
      ) : null}

      {modal === 'import' ? (
        <ImportUsersModal
          onClose={closeUserModal}
          onImported={handleUsersImported}
        />
      ) : null}

      {importResult ? (
        <UserImportResultModal
          onClose={() => setImportResult(null)}
          result={importResult}
        />
      ) : null}

      {passwordResult ? (
        <TemporaryPasswordModal
          onClose={() => setPasswordResult(null)}
          result={passwordResult}
        />
      ) : null}
    </Page>
  )
}

const MAX_IMPORT_FILE_SIZE = 2 * 1024 * 1024

function importFailureLabel(row: ImportFailedRow): string {
  const reasons: Record<string, string> = {
    ROW_NAME_EMPTY: 'Nama wajib diisi.',
    ROW_NAME_TOO_LONG: 'Nama terlalu panjang.',
    ROW_EMAIL_INVALID: 'Format email tidak valid.',
    ROW_EMAIL_ALREADY_USED: 'Email sudah digunakan.',
    ROW_ROLE_INVALID: 'Peran harus teacher atau student.',
    ROW_CLASS_NOT_FOUND: 'Kelas tidak ditemukan.',
    ROW_SUBJECT_NOT_FOUND: 'Mapel tidak ditemukan.',
  }
  return reasons[row.reason] ?? row.reason
}

function importErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    const messages: Record<string, string> = {
      FILE_MISSING: 'Pilih berkas CSV terlebih dahulu.',
      EMPTY_FILE: 'Berkas kosong atau hanya berisi header.',
      HEADER_INVALID: 'Header CSV tidak cocok dengan template.',
      ROWS_TOO_MANY: 'Berkas CSV maksimal berisi 500 baris data.',
      FILE_TOO_LARGE: 'Ukuran berkas CSV maksimal 2 MB.',
    }
    return messages[error.code] ?? error.message
  }
  return errorMessage(error)
}

function downloadUserTemplate() {
  downloadCsv('contoh-impor-pengguna.csv', [
    ['name', 'email', 'role', 'class', 'subject'],
    ['Contoh Siswa', 'siswa@example.com', 'student', 'Nama Kelas', ''],
    ['Contoh Guru', 'guru@example.com', 'teacher', '', 'Nama Mapel'],
  ])
}

function ImportUsersModal({
  onClose,
  onImported,
}: {
  onClose: () => void
  onImported: (result: ImportUsersResult) => void
}) {
  const [file, setFile] = useState<File | null>(null)
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const submit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!file) {
      setError('Pilih berkas CSV terlebih dahulu.')
      return
    }
    if (file.size > MAX_IMPORT_FILE_SIZE) {
      setError('Ukuran berkas CSV maksimal 2 MB.')
      return
    }

    const formData = new FormData()
    formData.append('file', file)
    setSubmitting(true)
    setError('')
    try {
      const result = await api.post<ImportUsersResult>(
        endpoints.admin.userImport,
        formData,
      )
      onImported(result)
    } catch (requestError) {
      setError(importErrorMessage(requestError))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Modal onClose={submitting ? undefined : onClose} variant="admin">
      <header className="mb-[18px] flex items-start justify-between">
        <div>
          <h2 className="m-0 font-heading text-[18px]">Impor akun dari CSV</h2>
          <p className="mb-0 mt-1 text-[9px] text-muted">
            Maksimal 500 baris dan 2 MB. Siswa perlu nama kelas, guru perlu nama
            mapel yang sudah terdaftar.
          </p>
        </div>
        <button
          aria-label="Tutup"
          className="border-0 bg-transparent disabled:opacity-45"
          disabled={submitting}
          onClick={onClose}
          type="button"
        >
          <Icon name="close" />
        </button>
      </header>
      <form onSubmit={(event) => void submit(event)}>
        <label className="mb-2 block text-[9px] font-bold" htmlFor="user-import-file">
          Berkas CSV
        </label>
        <input
          accept=".csv,text/csv"
          className="block w-full rounded-lg border border-line p-3 text-[10px]"
          disabled={submitting}
          id="user-import-file"
          onChange={(event) => {
            setFile(event.target.files?.[0] ?? null)
            setError('')
          }}
          type="file"
        />
        {error ? (
          <div
            className="mt-[13px] rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
            role="alert"
          >
            {error}
          </div>
        ) : null}
        <div className="mt-5 flex flex-wrap justify-between gap-2">
          <Button
            disabled={submitting}
            onClick={downloadUserTemplate}
            type="button"
            variant="secondary"
          >
            Unduh contoh CSV
          </Button>
          <div className="flex gap-2">
            <Button
              disabled={submitting}
              onClick={onClose}
              type="button"
              variant="ghost"
            >
              Batal
            </Button>
            <Button disabled={submitting} type="submit">
              {submitting ? 'Mengimpor...' : 'Kirim'}
            </Button>
          </div>
        </div>
      </form>
    </Modal>
  )
}

function UserImportResultModal({
  result,
  onClose,
}: {
  result: ImportUsersResult
  onClose: () => void
}) {
  const [copyState, setCopyState] = useState<'idle' | 'copied' | 'failed'>('idle')

  const passwordRows = result.temporary_passwords.map((password) => [
    password.name,
    password.email,
    password.temporary_password,
  ])
  const copyAll = async () => {
    const text = [
      'Nama\tEmail\tPassword sementara',
      ...passwordRows.map((row) => row.join('\t')),
    ].join('\n')
    const copied = await copyToClipboard(text)
    setCopyState(copied ? 'copied' : 'failed')
  }

  return (
    <Modal onClose={onClose} variant="admin">
      <header className="mb-4 flex items-start justify-between">
        <div>
          <h2 className="m-0 font-heading text-[18px]">Hasil impor akun</h2>
          <p className="mb-0 mt-1 text-[10px] text-muted">
            {result.created_count} akun dibuat · {result.failed_rows.length} baris
            gagal
          </p>
        </div>
        <button
          aria-label="Tutup laporan impor"
          className="border-0 bg-transparent"
          onClick={onClose}
          type="button"
        >
          <Icon name="close" />
        </button>
      </header>

      {result.failed_rows.length ? (
        <section className="mb-4">
          <h3 className="mb-2 mt-0 text-[11px]">Baris gagal</h3>
          <div className="max-h-40 overflow-auto rounded-lg border border-line">
            <table>
              <thead>
                <tr>
                  <th>Baris</th>
                  <th>Email</th>
                  <th>Alasan</th>
                </tr>
              </thead>
              <tbody>
                {result.failed_rows.map((row, index) => (
                  <tr key={`${row.row}-${row.email}-${index}`}>
                    <td>{row.row}</td>
                    <td>{row.email || '-'}</td>
                    <td>{importFailureLabel(row)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      ) : null}

      {result.temporary_passwords.length ? (
        <section>
          <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
            <h3 className="m-0 text-[11px]">Password sementara</h3>
            <div className="flex gap-2">
              <Button onClick={() => void copyAll()} variant="secondary">
                {copyState === 'copied'
                  ? 'Tersalin'
                  : copyState === 'failed'
                    ? 'Gagal menyalin'
                    : 'Salin semua'}
              </Button>
              <Button
                onClick={() =>
                  downloadCsv('password-sementara.csv', [
                    ['name', 'email', 'temporary_password'],
                    ...passwordRows,
                  ])
                }
                variant="secondary"
              >
                Unduh CSV
              </Button>
            </div>
          </div>
          <div className="max-h-52 overflow-auto rounded-lg border border-line">
            <table>
              <thead>
                <tr>
                  <th>Nama</th>
                  <th>Email</th>
                  <th>Password sementara</th>
                </tr>
              </thead>
              <tbody>
                {result.temporary_passwords.map((password) => (
                  <tr key={password.email}>
                    <td>{password.name}</td>
                    <td>{password.email}</td>
                    <td>
                      <code className="select-all">{password.temporary_password}</code>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <p className="mb-0 mt-2 text-[8px] text-muted">
            Simpan password sekarang. Setiap pengguna wajib menggantinya saat
            login pertama.
          </p>
        </section>
      ) : null}

      <Button className="mt-5 w-full" onClick={onClose}>
        Selesai
      </Button>
    </Modal>
  )
}

function UserFormModal({
  mode,
  userId,
  onClose,
  onSaved,
}: {
  mode: 'add' | 'edit'
  userId?: number
  onClose: () => void
  onSaved: (user: AdminUserListItem, initialPassword?: string) => void
}) {
  const isEdit = mode === 'edit'
  const [submitting, setSubmitting] = useState(false)
  const optionsResource = useResource<AdminUserOptions>(
    endpoints.admin.userOptions,
  )
  const detailResource = useResource<AdminUserListItem>(
    isEdit && userId ? endpoints.admin.user(userId) : null,
  )

  return (
    <Modal
      onClose={submitting ? undefined : onClose}
      variant="admin"
    >
      <header className="mb-[18px] flex items-start justify-between">
        <div>
          <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
            {isEdit ? 'PENGELOLAAN AKUN' : 'AKUN BARU'}
          </span>
          <h2 className="m-0 font-heading text-[18px]">
            {isEdit ? 'Ubah Pengguna' : 'Tambah Pengguna'}
          </h2>
        </div>
        <button
          className="border-0 bg-transparent disabled:cursor-not-allowed disabled:opacity-45"
          disabled={submitting}
          onClick={onClose}
          type="button"
        >
          <Icon name="close" />
        </button>
      </header>

      {optionsResource.status !== 'ready' ? (
        optionsResource.status === 'loading' ? (
          <LoadingState>Memuat pilihan kelas dan mapel...</LoadingState>
        ) : (
          <ErrorState
            action={
              <div className="flex gap-2">
                <Button onClick={optionsResource.retry} variant="secondary">
                  Coba lagi
                </Button>
                <Button onClick={onClose} variant="ghost">
                  Tutup
                </Button>
              </div>
            }
            title="Pilihan kelas dan mapel gagal dimuat."
          >
            {optionsResource.status === 'error'
              ? optionsResource.error
              : 'Pilihan kelas dan mapel belum tersedia.'}
          </ErrorState>
        )
      ) : isEdit && detailResource.status !== 'ready' ? (
        detailResource.status === 'loading' ? (
          <LoadingState>Memuat data pengguna...</LoadingState>
        ) : (
          <ErrorState
            action={
              <div className="flex gap-2">
                <Button onClick={detailResource.retry} variant="secondary">
                  Coba lagi
                </Button>
                <Button onClick={onClose} variant="ghost">
                  Tutup
                </Button>
              </div>
            }
            title="Data pengguna gagal dimuat."
          >
            {detailResource.status === 'error'
              ? detailResource.error
              : 'Pengguna yang ingin diubah tidak ditemukan.'}
          </ErrorState>
        )
      ) : (
        <UserForm
          mode={mode}
          onClose={onClose}
          onSaved={onSaved}
          onSubmittingChange={setSubmitting}
          options={optionsResource.data}
          submitting={submitting}
          user={isEdit && detailResource.status === 'ready' ? detailResource.data : null}
        />
      )}
    </Modal>
  )
}

function UserForm({
  mode,
  user,
  options,
  submitting,
  onSubmittingChange,
  onClose,
  onSaved,
}: {
  mode: 'add' | 'edit'
  user: AdminUserListItem | null
  options: AdminUserOptions
  submitting: boolean
  onSubmittingChange: (value: boolean) => void
  onClose: () => void
  onSaved: (user: AdminUserListItem, initialPassword?: string) => void
}) {
  const isEdit = mode === 'edit'
  const [name, setName] = useState(user?.name ?? '')
  const [email, setEmail] = useState(user?.email ?? '')
  const [password, setPassword] = useState(() =>
    isEdit ? '' : generateTemporaryPassword(),
  )
  const [selectedRole, setSelectedRole] = useState<AdminUserRole>('student')
  const [classId, setClassId] = useState(
    user?.class_id ? String(user.class_id) : '',
  )
  const [subjectId, setSubjectId] = useState(
    user?.subject_id ? String(user.subject_id) : '',
  )
  const [error, setError] = useState('')

  const role: AdminUserRole = isEdit ? (user?.role ?? 'student') : selectedRole
  const fieldClass =
    'mt-[6px] block w-full rounded-lg border border-line bg-surface p-[10px] text-[10px] disabled:bg-[#f2f4f3] disabled:text-muted'

  const save = async () => {
    setError('')

    if (!name.trim()) {
      setError('Nama lengkap wajib diisi.')
      return
    }
    if (!email.trim()) {
      setError('Email wajib diisi.')
      return
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) {
      setError('Format email belum benar.')
      return
    }
    if (!isEdit && password.length < 8) {
      setError('Password awal minimal 8 karakter.')
      return
    }
    if (role === 'student' && !classId) {
      setError('Pilih kelas untuk siswa.')
      return
    }
    if (role === 'teacher' && !subjectId) {
      setError('Pilih mapel untuk guru.')
      return
    }

    onSubmittingChange(true)

    try {
      if (isEdit && user) {
        const input: UpdateAdminUserInput = {
          name: name.trim(),
          email: email.trim(),
          class_id: role === 'student' ? Number(classId) : null,
          subject_id: role === 'teacher' ? Number(subjectId) : null,
        }
        const saved = await api.put<AdminUserListItem>(
          endpoints.admin.user(user.id),
          input,
        )
        onSaved(saved)
      } else {
        const input: CreateAdminUserInput = {
          name: name.trim(),
          email: email.trim(),
          password,
          role,
          class_id: role === 'student' ? Number(classId) : null,
          subject_id: role === 'teacher' ? Number(subjectId) : null,
        }
        const saved = await api.post<AdminUserListItem>(
          endpoints.admin.users,
          input,
        )
        onSaved(saved, password)
      }
    } catch (requestError) {
      setError(adminUserErrorMessage(requestError))
    } finally {
      onSubmittingChange(false)
    }
  }

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    void save()
  }

  return (
    <form noValidate onSubmit={handleSubmit}>
      <div className="flex flex-col gap-[13px]">
        <label className="text-[10px] font-bold">
          Nama lengkap
          <input
            className={fieldClass}
            onChange={(event) => setName(event.target.value)}
            value={name}
          />
        </label>
        <label className="text-[10px] font-bold">
          Email
          <input
            className={fieldClass}
            onChange={(event) => setEmail(event.target.value)}
            type="email"
            value={email}
          />
        </label>
        <label className="text-[10px] font-bold">
          Peran
          {isEdit ? (
            <input className={fieldClass} disabled value={roleLabels[role]} />
          ) : (
            <select
              className={fieldClass}
              onChange={(event) => {
                setSelectedRole(event.target.value as AdminUserRole)
                setError('')
              }}
              value={selectedRole}
            >
              <option value="student">Siswa</option>
              <option value="teacher">Guru</option>
            </select>
          )}
        </label>

        {role === 'student' ? (
          <label className="text-[10px] font-bold">
            Kelas
            <select
              className={fieldClass}
              onChange={(event) => setClassId(event.target.value)}
              value={classId}
            >
              <option value="">Pilih kelas</option>
              {options.classes.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </select>
            {options.classes.length === 0 ? (
              <span className="mt-[5px] block text-[8px] font-normal text-muted">
                Belum ada kelas. Tambahkan kelas terlebih dahulu.
              </span>
            ) : null}
          </label>
        ) : (
          <label className="text-[10px] font-bold">
            Mapel
            <select
              className={fieldClass}
              onChange={(event) => setSubjectId(event.target.value)}
              value={subjectId}
            >
              <option value="">Pilih mapel</option>
              {options.subjects.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </select>
            {options.subjects.length === 0 ? (
              <span className="mt-[5px] block text-[8px] font-normal text-muted">
                Belum ada mapel. Tambahkan mapel terlebih dahulu.
              </span>
            ) : null}
          </label>
        )}

        {!isEdit ? (
          <label className="text-[10px] font-bold">
            Password sementara
            <input
              autoComplete="new-password"
              className={fieldClass}
              onChange={(event) => setPassword(event.target.value)}
              placeholder="Minimal 8 karakter"
              type="text"
              value={password}
            />
            <span className="mt-[5px] block text-[8px] font-normal text-muted">
              Password ini dibuat otomatis dan hanya ditampilkan sekali setelah
              akun disimpan. Pengguna wajib menggantinya saat login.
            </span>
            <button
              className="mt-[5px] border-0 bg-transparent p-0 text-[8px] font-bold text-brand"
              onClick={() => setPassword(generateTemporaryPassword())}
              type="button"
            >
              Acak ulang password
            </button>
          </label>
        ) : null}
      </div>

      {error ? (
        <div
          className="mt-[13px] rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
          role="alert"
        >
          {error}
        </div>
      ) : null}

      <div className="mt-5 flex justify-end gap-2">
        <Button disabled={submitting} onClick={onClose} variant="secondary">
          Batal
        </Button>
        <Button disabled={submitting} type="submit">
          {submitting
            ? 'Menyimpan...'
            : isEdit
              ? 'Simpan perubahan'
              : 'Simpan akun'}
        </Button>
      </div>
    </form>
  )
}

function TemporaryPasswordModal({
  result,
  onClose,
}: {
  result: { title: string; password: string; email: string }
  onClose: () => void
}) {
  const [copyState, setCopyState] = useState<'idle' | 'copied' | 'failed'>(
    'idle',
  )

  const copy = async () => {
    const copied = await copyToClipboard(result.password)
    setCopyState(copied ? 'copied' : 'failed')
  }

  return (
    <Modal onClose={onClose} variant="compact">
      <span className="mx-auto mb-[13px] flex h-[48px] w-[48px] items-center justify-center rounded-full border border-[#c9e1d5] bg-brand-soft text-brand">
        <Icon name="check" size={23} />
      </span>
      <h2 className="mb-[6px] mt-0 text-center font-heading text-[18px]">
        {result.title}
      </h2>
      <p className="m-0 text-center text-[10px] text-muted">
        Simpan password untuk {result.email}. Password hanya ditampilkan sekali.
      </p>
      <div className="mt-[14px] grid grid-cols-[1fr_auto] gap-[7px] rounded-lg bg-brand-soft p-3">
        <span className="col-span-2 text-[8px]">Password sementara</span>
        <code className="select-all text-[14px] font-bold text-brand">
          {result.password}
        </code>
        <button
          className="flex items-center gap-1 rounded-[6px] border border-line bg-surface p-[5px_8px] text-[8px]"
          onClick={() => void copy()}
          type="button"
        >
          <Icon name="clipboard" size={15} />
          {copyState === 'copied'
            ? 'Tersalin'
            : copyState === 'failed'
              ? 'Gagal menyalin'
              : 'Salin'}
        </button>
        <p className="col-span-2 m-0 text-[7px] text-muted">
          Salin sekarang. Pengguna wajib mengganti password ini saat login
          berikutnya.
        </p>
      </div>
      <Button className="mt-4 w-full" onClick={onClose}>
        Selesai
      </Button>
    </Modal>
  )
}
