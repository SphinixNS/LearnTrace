import { useEffect, useState, type FormEvent } from 'react'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Modal } from '../../components/app/Modal'
import { Page, PageHeader } from '../../components/app/Page'
import { EmptyState, ErrorState, LoadingState } from '../../components/app/states'
import { ApiError, api, errorMessage } from '../../lib/api'
import { endpoints } from '../../lib/endpoints'
import type { AdminSubjectOption, Paginated, Subject } from '../../lib/types'
import { useResource } from '../../lib/useResource'

const PAGE_SIZE = 20

function subjectErrorMessage(error: unknown) {
  if (error instanceof ApiError) {
    if (error.code === 'SUBJECT_IN_USE') {
      return 'Mapel tidak dapat dihapus karena masih digunakan oleh guru atau kelas.'
    }
    if (error.code === 'SUBJECT_NAME_ALREADY_USED') {
      return 'Nama mapel sudah dipakai. Gunakan nama lain.'
    }
    if (error.code === 'SUBJECT_NOT_FOUND') {
      return 'Mapel tidak ditemukan. Muat ulang daftar mapel.'
    }
    if (error.code === 'VALIDATION_ERROR') {
      return error.message || 'Periksa kembali nama mapel.'
    }
  }
  return errorMessage(error)
}

function SubjectFormModal({
  subject,
  onClose,
  onSaved,
}: {
  subject: Subject | null
  onClose: () => void
  onSaved: (saved: Subject, created: boolean) => void
}) {
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const details = useResource<Subject & { teachers: AdminSubjectOption[] }>(
    subject ? endpoints.admin.subject(subject.id) : null,
  )

  const save = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const formData = new FormData(event.currentTarget)
    const trimmed = String(formData.get('name') ?? '').trim()
    if (!trimmed) {
      setError('Nama mapel wajib diisi.')
      return
    }
    setBusy(true)
    setError('')
    try {
      const saved = subject
        ? await api.put<Subject>(endpoints.admin.subject(subject.id), { name: trimmed })
        : await api.post<Subject>(endpoints.admin.subjects, { name: trimmed })
      onSaved(saved, !subject)
    } catch (requestError) {
      setError(subjectErrorMessage(requestError))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal onClose={busy ? undefined : onClose} variant="compact">
      <header className="mb-[18px] flex items-start justify-between">
        <h2 className="m-0 font-heading text-[18px]">{subject ? 'Ubah Mapel' : 'Tambah Mapel'}</h2>
        <button className="border-0 bg-transparent" onClick={onClose} type="button">
          <Icon name="close" />
        </button>
      </header>
      {subject && details.status === 'loading' ? (
        <LoadingState>Memuat detail mapel...</LoadingState>
      ) : subject && details.status !== 'ready' ? (
        <ErrorState
          action={<Button onClick={details.retry} variant="secondary">Coba lagi</Button>}
          title="Detail mapel gagal dimuat."
        >
          {details.status === 'error' ? details.error : 'Data mapel tidak ditemukan.'}
        </ErrorState>
      ) : (
        <form noValidate onSubmit={(event) => void save(event)}>
          {subject && details.status === 'ready' && details.data.teachers.length > 0 ? (
            <div className="mb-3 rounded-lg bg-[#f7f9f8] p-3 text-[9px] text-muted">
              Guru pemegang mapel: {details.data.teachers.map((teacher) => teacher.name).join(', ')}
            </div>
          ) : null}
          <label className="block text-[10px] font-bold">
            Nama mapel
            <input
              autoFocus
              className="mt-[6px] block w-full rounded-lg border border-line p-[10px]"
              maxLength={120}
              defaultValue={subject && details.status === 'ready' ? details.data.name : ''}
              name="name"
              onChange={() => setError('')}
            />
          </label>
          {error ? <div className="mt-[13px] rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]" role="alert">{error}</div> : null}
          <div className="mt-5 flex justify-end gap-2">
            <Button disabled={busy} onClick={onClose} variant="secondary">Batal</Button>
            <Button disabled={busy || (subject != null && details.status !== 'ready')} type="submit">
              {busy ? 'Menyimpan...' : 'Simpan'}
            </Button>
          </div>
        </form>
      )}
    </Modal>
  )
}

function DeleteSubjectModal({
  subject,
  onClose,
  onDeleted,
}: {
  subject: Subject
  onClose: () => void
  onDeleted: () => void
}) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const remove = async () => {
    setBusy(true)
    setError('')
    try {
      await api.delete(endpoints.admin.subject(subject.id))
      onDeleted()
    } catch (requestError) {
      setError(subjectErrorMessage(requestError))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal onClose={busy ? undefined : onClose} variant="compact">
      <h2 className="mb-2 mt-0 font-heading text-[18px]">Hapus mapel {subject.name}?</h2>
      <p className="m-0 text-[10px] leading-[1.5] text-muted">Mapel yang masih digunakan oleh guru atau kelas tidak dapat dihapus.</p>
      {error ? <div className="mt-[13px] rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]" role="alert">{error}</div> : null}
      <div className="mt-5 flex justify-end gap-2">
        <Button disabled={busy} onClick={onClose} variant="secondary">Batal</Button>
        <Button disabled={busy} onClick={() => void remove()} variant="danger">{busy ? 'Menghapus...' : 'Hapus mapel'}</Button>
      </div>
    </Modal>
  )
}

export function AdminSubjectsPage() {
  const [query, setQuery] = useState('')
  const [page, setPage] = useState(1)
  const [modal, setModal] = useState<'add' | 'edit' | 'delete' | null>(null)
  const [activeSubject, setActiveSubject] = useState<Subject | null>(null)
  const [notice, setNotice] = useState('')
  const resource = useResource<Paginated<Subject>>(
    `${endpoints.admin.subjects}?search=${encodeURIComponent(query)}&page=${page}&limit=${PAGE_SIZE}`,
  )

  useEffect(() => {
    if (!notice) return
    const timer = window.setTimeout(() => setNotice(''), 3500)
    return () => window.clearTimeout(timer)
  }, [notice])

  const startEdit = (subject: Subject) => { setActiveSubject(subject); setModal('edit') }

  return (
    <Page>
      <PageHeader
        action={<Button onClick={() => { setActiveSubject(null); setModal('add') }}><Icon name="plus" size={16} /> Tambah Mapel</Button>}
        copy="Setiap guru memegang tepat satu mapel."
        eyebrow="ADMINISTRASI"
        title="Mapel"
      />
      {notice ? <div className="mb-3 rounded-lg border border-[#c9e1d5] bg-brand-soft px-3 py-2 text-[9px] text-brand" role="status">{notice}</div> : null}
      <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
        <div className="flex items-center justify-between gap-3 p-5 max-[760px]:flex-col max-[760px]:items-stretch">
          <label className="flex w-full max-w-[280px] items-center gap-2 rounded-lg border border-line bg-surface px-[11px] text-muted max-[760px]:max-w-none">
            <Icon name="search" size={16} />
            <input className="h-[30px] w-full border-0 bg-transparent text-[9px] outline-none" onChange={(event) => { setQuery(event.target.value); setPage(1) }} placeholder="Cari mapel..." value={query} />
          </label>
          <Button onClick={resource.retry} variant="secondary"><Icon name="arrow" size={14} /> Muat ulang</Button>
        </div>
        <div className="overflow-x-auto">
          {resource.status === 'loading' ? <div className="p-6"><LoadingState>Memuat mapel...</LoadingState></div> : resource.status === 'error' ? (
            <div className="p-6"><ErrorState action={<Button onClick={resource.retry} variant="secondary">Coba lagi</Button>} title="Data mapel gagal dimuat.">{resource.error}</ErrorState></div>
          ) : resource.status === 'not_found' ? (
            <EmptyState title="Mapel tidak ditemukan" description="Data mapel tidak tersedia." action={<Button onClick={resource.retry} variant="secondary">Coba lagi</Button>} />
          ) : resource.status === 'empty' || resource.data.items.length === 0 ? (
            <EmptyState title={query ? 'Mapel tidak ditemukan' : 'Belum ada mapel'} description={query ? 'Ubah kata pencarian atau coba lagi.' : 'Tambahkan mapel untuk mulai mengelola pengampu.'} />
          ) : (
            <table>
              <thead><tr><th>Nama Mapel</th><th>Jumlah Guru</th><th>Jumlah Kelas</th><th>Aksi</th></tr></thead>
              <tbody>
                {resource.data.items.map((subject) => (
                  <tr key={subject.id}>
                    <td><b>{subject.name}</b></td>
                    <td>{subject.teacher_count} guru</td>
                    <td>{subject.class_count} kelas</td>
                    <td><div className="flex items-center gap-[9px]">
                      <button className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-brand" onClick={() => startEdit(subject)} type="button">Ubah</button>
                      <button className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-[#a45d68]" onClick={() => { setActiveSubject(subject); setModal('delete') }} type="button">Hapus</button>
                    </div></td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
        {resource.status === 'ready' && resource.data.items.length > 0 ? (
          <div className="flex items-center justify-between border-t border-line bg-[#f6f8f7] p-[10px_15px] text-[8px] text-muted">
            <span>Menampilkan {resource.data.items.length} dari {resource.data.total} mapel</span>
            <div className="flex items-center gap-2">
              <Button disabled={page <= 1} onClick={() => setPage((value) => value - 1)} variant="secondary">Sebelumnya</Button>
              <Badge>{resource.data.page} / {Math.max(1, Math.ceil(resource.data.total / PAGE_SIZE))}</Badge>
              <Button disabled={page * PAGE_SIZE >= resource.data.total} onClick={() => setPage((value) => value + 1)} variant="secondary">Berikutnya</Button>
            </div>
          </div>
        ) : null}
      </section>
      {modal === 'add' || modal === 'edit' ? <SubjectFormModal key={`${modal}-${activeSubject?.id ?? 'new'}`} subject={modal === 'edit' ? activeSubject : null} onClose={() => setModal(null)} onSaved={(saved, created) => { setModal(null); setActiveSubject(null); resource.retry(); setNotice(`${saved.name} berhasil ${created ? 'ditambahkan' : 'diperbarui'}.`) }} /> : null}
      {modal === 'delete' && activeSubject ? <DeleteSubjectModal subject={activeSubject} onClose={() => setModal(null)} onDeleted={() => { const deletedName = activeSubject.name; setModal(null); setActiveSubject(null); resource.retry(); setNotice(`${deletedName} berhasil dihapus.`) }} /> : null}
    </Page>
  )
}
