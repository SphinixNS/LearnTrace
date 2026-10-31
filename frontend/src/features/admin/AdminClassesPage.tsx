import { useEffect, useState, type FormEvent } from 'react'
import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Modal } from '../../components/app/Modal'
import { Page, PageHeader } from '../../components/app/Page'
import { TaskSymbol } from '../../components/app/TaskSymbol'
import { ErrorState, LoadingState } from '../../components/app/states'
import { ApiError, api, errorMessage } from '../../lib/api'
import { endpoints } from '../../lib/endpoints'
import type { ClassRoom, Paginated } from '../../lib/types'
import { useResource } from '../../lib/useResource'

const PAGE_LIMIT = 20

type Notice = {
  tone: 'success' | 'error'
  message: string
}

function classErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    switch (error.code) {
      case 'CLASS_NAME_ALREADY_USED':
        return 'Nama kelas sudah dipakai. Gunakan nama lain.'
      case 'CLASS_NOT_EMPTY':
        return 'Kelas tidak dapat dihapus karena masih memiliki siswa atau tugas.'
      case 'CLASS_NOT_FOUND':
        return 'Kelas tidak ditemukan. Muat ulang daftar kelas.'
      case 'VALIDATION_ERROR':
        return error.message || 'Periksa kembali nama kelas.'
      case 'INTERNAL_SERVER_ERROR':
        return 'Terjadi kesalahan di server. Coba lagi beberapa saat lagi.'
      default:
        return error.message
    }
  }

  return errorMessage(error)
}

function classInitials(name: string) {
  return name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? '')
    .join('')
}

export function AdminClassesPage() {
  const go = useGo()
  const [searchInput, setSearchInput] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [modal, setModal] = useState<null | 'add' | 'edit' | 'delete'>(null)
  const [activeClass, setActiveClass] = useState<ClassRoom | null>(null)
  const [notice, setNotice] = useState<Notice | null>(null)

  const params = new URLSearchParams()
  params.set('page', String(page))
  params.set('limit', String(PAGE_LIMIT))
  if (search) params.set('search', search)

  const list = useResource<Paginated<ClassRoom>>(
    `${endpoints.admin.classes}?${params.toString()}`,
  )

  const items = list.status === 'ready' ? list.data.items : []
  const total = list.status === 'ready' ? list.data.total : 0
  const totalPages = Math.max(1, Math.ceil(total / PAGE_LIMIT))
  const hasSearch = Boolean(search)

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
    setActiveClass(null)
    setModal('add')
  }

  const openEditModal = (classroom: ClassRoom) => {
    setActiveClass(classroom)
    setModal('edit')
  }

  const openDeleteModal = (classroom: ClassRoom) => {
    setActiveClass(classroom)
    setModal('delete')
  }

  const closeModal = () => {
    setModal(null)
    setActiveClass(null)
  }

  const handleSaved = (name: string, created: boolean) => {
    closeModal()
    setNotice({
      tone: 'success',
      message: created
        ? `Kelas ${name} berhasil dibuat.`
        : `Nama kelas berhasil diubah menjadi ${name}.`,
    })

    // Kelas baru harus langsung terlihat: bersihkan pencarian dan kembali ke
    // halaman pertama, lalu muat ulang daftar.
    if (created) {
      setSearchInput('')
      setSearch('')
      setPage(1)
    }
    list.retry()
  }

  const handleDeleted = (name: string) => {
    closeModal()
    setNotice({ tone: 'success', message: `Kelas ${name} berhasil dihapus.` })

    if (items.length <= 1 && page > 1) {
      setPage(page - 1)
    } else {
      list.retry()
    }
  }

  return (
    <Page>
      <PageHeader
        action={
          <Button onClick={openAddModal}>
            <Icon name="plus" size={16} /> Buat Kelas
          </Button>
        }
        copy="Kelas tidak memiliki guru pengampu tunggal."
        eyebrow="ADMINISTRASI"
        title="Kelas"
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
              aria-label="Cari nama kelas"
              className="h-[30px] w-full border-0 bg-transparent text-[9px] outline-none"
              onChange={(event) => setSearchInput(event.target.value)}
              placeholder="Cari nama kelas..."
              value={searchInput}
            />
          </label>
          <button
            className="inline-flex items-center gap-[5px] whitespace-nowrap rounded-[7px] border border-line bg-surface p-[8px_10px] text-[8px] font-bold text-brand disabled:cursor-not-allowed disabled:opacity-45"
            disabled={list.status === 'loading'}
            onClick={list.retry}
            type="button"
          >
            <Icon name="arrow" size={14} /> Muat ulang
          </button>
        </div>

        {list.status === 'loading' ? (
          <div className="flex min-h-[230px] items-center justify-center p-6">
            <LoadingState className="max-w-[320px]">
              Memuat kelas...
            </LoadingState>
          </div>
        ) : list.status === 'error' || list.status === 'not_found' ? (
          <div className="flex min-h-[230px] items-center justify-center p-6">
            <ErrorState
              action={
                <Button onClick={list.retry} variant="secondary">
                  Coba lagi
                </Button>
              }
              className="w-full max-w-[320px]"
              title="Data kelas gagal dimuat."
            >
              {list.status === 'error'
                ? list.error
                : 'Data kelas tidak ditemukan.'}
            </ErrorState>
          </div>
        ) : items.length ? (
          <div className="grid grid-cols-2 gap-3 p-[17px] max-[760px]:grid-cols-1">
            {items.map((classroom) => (
              <article
                className="rounded-[11px] border border-line bg-surface p-[19px]"
                key={classroom.id}
              >
                <div className="flex items-center gap-[14px] max-[760px]:flex-wrap">
                  <button
                    className="flex flex-1 items-center gap-[14px] border-0 bg-transparent p-0 text-left"
                    onClick={() => go(paths.admin.classDetail(classroom.id))}
                    type="button"
                  >
                    <TaskSymbol>{classInitials(classroom.name)}</TaskSymbol>
                    <span className="flex-1">
                      <b className="block font-heading text-[15px]">
                        {classroom.name}
                      </b>
                      <span className="mt-[3px] block text-[8px] text-muted">
                        <b>{classroom.student_count}</b> siswa ·{' '}
                        <b>{classroom.subject_count}</b> mapel
                      </span>
                    </span>
                  </button>
                  <Button
                    className="max-[760px]:ml-[62px]"
                    onClick={() => go(paths.admin.classDetail(classroom.id))}
                    variant="secondary"
                  >
                    Kelola <Icon name="arrow" size={15} />
                  </Button>
                </div>
                <div className="mt-[11px] flex items-center gap-[9px] border-t border-line pt-[9px]">
                  <button
                    className="whitespace-nowrap border-0 bg-transparent p-0 text-[8px] font-bold text-brand"
                    onClick={() => openEditModal(classroom)}
                    type="button"
                  >
                    Ubah nama
                  </button>
                  <button
                    className="whitespace-nowrap border-0 bg-transparent p-0 text-[8px] font-bold text-muted"
                    onClick={() => openDeleteModal(classroom)}
                    type="button"
                  >
                    Hapus
                  </button>
                </div>
              </article>
            ))}
          </div>
        ) : (
          <div className="flex min-h-[230px] flex-col items-center justify-center p-5 text-center text-muted">
            <Icon name={hasSearch ? 'search' : 'class'} size={24} />
            <b className="mt-2 block text-[11px] text-ink">
              {hasSearch ? 'Kelas tidak ditemukan' : 'Belum ada kelas'}
            </b>
            <span className="mt-[3px] block text-[8px]">
              {hasSearch
                ? 'Ubah kata pencarian yang dipakai.'
                : 'Buat kelas pertama untuk mulai menampung siswa.'}
            </span>
            {!hasSearch ? (
              <Button className="mt-3" onClick={openAddModal} variant="secondary">
                <Icon name="plus" size={15} /> Buat Kelas
              </Button>
            ) : null}
          </div>
        )}

        <div className="flex items-center gap-[6px] border-t border-line bg-[#f6f8f7] p-[10px_15px] text-[8px] text-muted">
          <Icon name="info" size={15} /> Kelas yang masih memiliki siswa atau
          tugas tidak dapat dihapus.
        </div>

        {list.status === 'ready' && total > 0 ? (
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
              Halaman {page} dari {totalPages} · {total} kelas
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
        <ClassFormModal
          key="add"
          mode="add"
          onClose={closeModal}
          onSaved={handleSaved}
        />
      ) : null}

      {modal === 'edit' && activeClass ? (
        <ClassFormModal
          classroom={activeClass}
          key={`edit-${activeClass.id}`}
          mode="edit"
          onClose={closeModal}
          onSaved={handleSaved}
        />
      ) : null}

      {modal === 'delete' && activeClass ? (
        <DeleteClassModal
          classroom={activeClass}
          key={`delete-${activeClass.id}`}
          onClose={closeModal}
          onDeleted={handleDeleted}
        />
      ) : null}
    </Page>
  )
}

function ClassFormModal({
  mode,
  classroom,
  onClose,
  onSaved,
}: {
  mode: 'add' | 'edit'
  classroom?: ClassRoom
  onClose: () => void
  onSaved: (name: string, created: boolean) => void
}) {
  const isEdit = mode === 'edit' && classroom !== undefined
  const [name, setName] = useState(classroom?.name ?? '')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const save = async () => {
    setError('')

    const trimmed = name.trim()
    if (!trimmed) {
      setError('Nama kelas wajib diisi.')
      return
    }
    if (trimmed.length > 120) {
      setError('Nama kelas maksimal 120 karakter.')
      return
    }

    setSubmitting(true)

    try {
      if (isEdit && classroom) {
        await api.put<{ id: number; name: string }>(
          endpoints.admin.class(classroom.id),
          { name: trimmed },
        )
        onSaved(trimmed, false)
      } else {
        await api.post<{ id: number; name: string }>(endpoints.admin.classes, {
          name: trimmed,
        })
        onSaved(trimmed, true)
      }
    } catch (requestError) {
      setError(classErrorMessage(requestError))
    } finally {
      setSubmitting(false)
    }
  }

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    void save()
  }

  return (
    <Modal onClose={submitting ? undefined : onClose} variant="compact">
      <header className="mb-[18px] flex items-start justify-between">
        <h2 className="m-0 font-heading text-[18px]">
          {isEdit ? 'Ubah Nama Kelas' : 'Buat Kelas'}
        </h2>
        <button
          className="border-0 bg-transparent disabled:cursor-not-allowed disabled:opacity-45"
          disabled={submitting}
          onClick={onClose}
          type="button"
        >
          <Icon name="close" />
        </button>
      </header>

      <form noValidate onSubmit={handleSubmit}>
        <label className="block text-[10px] font-bold">
          Nama kelas
          <input
            className="mt-[6px] block w-full rounded-lg border border-line p-[10px] text-[10px]"
            onChange={(event) => {
              setName(event.target.value)
              setError('')
            }}
            placeholder="Contoh: XII RPL 1"
            value={name}
          />
        </label>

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
            {submitting ? 'Menyimpan...' : isEdit ? 'Simpan' : 'Buat Kelas'}
          </Button>
        </div>
      </form>
    </Modal>
  )
}

function DeleteClassModal({
  classroom,
  onClose,
  onDeleted,
}: {
  classroom: ClassRoom
  onClose: () => void
  onDeleted: (name: string) => void
}) {
  const [error, setError] = useState('')
  const [deleting, setDeleting] = useState(false)

  const remove = async () => {
    setDeleting(true)
    setError('')

    try {
      await api.delete(endpoints.admin.class(classroom.id))
      onDeleted(classroom.name)
    } catch (requestError) {
      setError(classErrorMessage(requestError))
    } finally {
      setDeleting(false)
    }
  }

  return (
    <Modal onClose={deleting ? undefined : onClose} variant="compact">
      <div className="mb-4 flex h-[42px] w-[42px] items-center justify-center rounded-[9px] bg-[#fbf0f1] text-[#8b4f5c]">
        <Icon name="info" />
      </div>
      <h2 className="mb-[6px] mt-0 font-heading text-[18px]">
        Hapus kelas {classroom.name}?
      </h2>
      <p className="m-0 text-[10px] leading-[1.5] text-muted">
        Kelas akan dihapus permanen. Kelas yang masih memiliki{' '}
        <b>{classroom.student_count} siswa</b> atau tugas yang tertaut tidak
        dapat dihapus.
      </p>

      {error ? (
        <div
          className="mt-[13px] rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
          role="alert"
        >
          {error}
        </div>
      ) : null}

      <div className="mt-5 flex justify-end gap-2">
        <Button disabled={deleting} onClick={onClose} variant="secondary">
          Batal
        </Button>
        <Button
          disabled={deleting}
          onClick={() => void remove()}
          variant="danger"
        >
          {deleting ? 'Menghapus...' : 'Hapus kelas'}
        </Button>
      </div>
    </Modal>
  )
}
