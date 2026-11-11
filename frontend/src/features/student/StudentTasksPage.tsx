import { useState } from 'react'
import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Page, PageHeader } from '../../components/app/Page'
import { EmptyState, ErrorState, LoadingState } from '../../components/app/states'
import { TaskSymbol } from '../../components/app/TaskSymbol'
import { endpoints } from '../../lib/endpoints'
import type { StudentAssignmentListItem, StudentAssignmentListResponse } from '../../lib/types'
import { useResource } from '../../lib/useResource'

const PAGE_SIZE = 20
const statusOptions = [
  { value: '', label: 'Semua status' },
  { value: 'not_started', label: 'Belum mulai' },
  { value: 'in_progress', label: 'Sedang dikerjakan' },
  { value: 'submitted', label: 'Sudah dikumpulkan' },
  { value: 'graded', label: 'Sudah dinilai' },
  { value: 'closed', label: 'Ditutup' },
]

function statusLabel(status: StudentAssignmentListItem['status']) {
  if (status === 'not_started') return 'Belum Mulai'
  if (status === 'in_progress') return 'Sedang Dikerjakan'
  if (status === 'submitted') return 'Sudah Dikumpulkan'
  if (status === 'graded') return 'Sudah Dinilai'
  return 'Ditutup'
}

function statusTone(status: StudentAssignmentListItem['status']) {
  if (status === 'in_progress') return 'blue' as const
  if (status === 'submitted') return 'purple' as const
  if (status === 'graded') return 'green' as const
  return 'neutral' as const
}

function formatDate(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? 'Tidak ditentukan' : new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' }).format(date)
}

export function StudentTasksPage() {
  const go = useGo()
  const [status, setStatus] = useState('')
  const [subjectId, setSubjectId] = useState('')
  const [page, setPage] = useState(1)
  const subjects = useResource<StudentAssignmentListResponse>(
    `${endpoints.student.assignments}?page=1&limit=${PAGE_SIZE}`,
  )
  const query = new URLSearchParams({ page: String(page), limit: String(PAGE_SIZE) })
  if (status) query.set('status', status)
  if (subjectId) query.set('subject_id', subjectId)
  const resource = useResource<StudentAssignmentListResponse>(`${endpoints.student.assignments}?${query.toString()}`)

  const openTask = (task: StudentAssignmentListItem) => {
    if (task.status === 'submitted') go(paths.student.submitted(task.id))
    else go(paths.student.assignment(task.id))
  }

  return (
    <Page>
      <PageHeader copy="Lihat instruksi dan tenggat, lalu lanjutkan tugasmu." eyebrow="PEMBELAJARAN" title="Tugas Saya" />
      <div className="mb-[22px] flex flex-wrap items-end justify-between gap-3">
        <label className="text-[9px] font-bold text-muted">Status
          <select className="mt-1 block h-[40px] min-w-[190px] rounded-lg border border-line bg-surface px-[10px] text-[10px] text-ink" onChange={(event) => { setStatus(event.target.value); setPage(1) }} value={status}>
            {statusOptions.map((option) => <option key={option.value} value={option.value}>{option.label}</option>)}
          </select>
        </label>
        <label className="text-[9px] font-bold text-muted">Mapel
          <select className="mt-1 block h-[40px] min-w-[190px] rounded-lg border border-line bg-surface px-[10px] text-[10px] text-ink" onChange={(event) => { setSubjectId(event.target.value); setPage(1) }} value={subjectId}>
            <option value="">Semua mapel</option>
            {subjects.status === 'ready' ? subjects.data.subject_options.map((subject) => <option key={subject.id} value={subject.id}>{subject.name}</option>) : null}
            {subjectId && subjects.status === 'ready' && !subjects.data.subject_options.some((subject) => String(subject.id) === subjectId) ? <option value={subjectId}>Mapel #{subjectId}</option> : null}
          </select>
        </label>
        {subjects.status === 'error' ? <span className="text-[9px] text-muted">Daftar mapel tidak dapat dimuat. <button className="border-0 bg-transparent p-0 font-bold text-brand" onClick={subjects.retry} type="button">Coba lagi</button></span> : null}
      </div>
      {resource.status === 'loading' ? <LoadingState>Memuat tugas...</LoadingState> : resource.status === 'error' ? <ErrorState action={<Button onClick={resource.retry} variant="secondary">Coba lagi</Button>} title="Daftar tugas gagal dimuat.">{resource.error}</ErrorState> : resource.status === 'not_found' ? <ErrorState action={<Button onClick={resource.retry} variant="secondary">Coba lagi</Button>} title="Daftar tugas tidak ditemukan.">Coba muat ulang daftar tugas.</ErrorState> : resource.status === 'empty' || resource.data.items.length === 0 ? (
        <EmptyState action={<Button onClick={resource.retry} variant="secondary">Muat ulang</Button>} description="Coba ubah filter status atau mapel." icon="task" title="Tidak ada tugas pada filter ini" />
      ) : <>
        <div className="grid grid-cols-3 gap-[14px] max-[1080px]:grid-cols-2 max-[760px]:grid-cols-1">
          {resource.data.items.map((task) => {
            const displayStatus = task.assignment_status === 'closed' ? 'closed' : task.status
            return <article className="flex min-h-[280px] flex-col rounded-[12px] border border-line bg-surface p-5" key={task.id}>
            <div className="mb-[22px] flex items-start justify-between"><TaskSymbol>{task.subject_name.slice(0, 2).toUpperCase()}</TaskSymbol><Badge tone={statusTone(displayStatus)}>{statusLabel(displayStatus)}</Badge></div>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">{task.subject_name}</span>
            <h2 className="mb-4 mt-[5px] min-h-[45px] font-heading text-[16px] leading-[1.4]">{task.title}</h2>
            <div className="mb-[17px] flex flex-wrap gap-4 border-y border-line py-3 text-[9px] text-muted"><span className="flex items-center gap-[5px]"><Icon name="clock" size={15} /> {formatDate(task.due_at)}</span><span className="flex items-center gap-[5px]"><Icon name="task" size={15} /> {task.question_count} soal</span></div>
            <Button className="mt-auto w-full" onClick={() => openTask(task)} variant="secondary">{displayStatus === 'closed' && displayStatus !== task.status ? 'Lihat detail' : displayStatus === 'in_progress' ? 'Lanjutkan' : displayStatus === 'submitted' ? 'Lihat pengumpulan' : displayStatus === 'graded' ? 'Lihat hasil' : 'Lihat detail'} <Icon name="arrow" size={16} /></Button>
          </article>
          })}
        </div>
        <div className="mt-4 flex items-center justify-between text-[9px] text-muted"><span>Menampilkan {resource.data.items.length} dari {resource.data.total} tugas</span><div className="flex items-center gap-2"><Button disabled={page <= 1} onClick={() => setPage((value) => value - 1)} variant="secondary">Sebelumnya</Button><span>Halaman {resource.data.page}</span><Button disabled={page * PAGE_SIZE >= resource.data.total} onClick={() => setPage((value) => value + 1)} variant="secondary">Berikutnya</Button></div></div>
      </>}
    </Page>
  )
}
