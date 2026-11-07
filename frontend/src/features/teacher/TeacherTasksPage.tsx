import { useState } from 'react'
import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Modal } from '../../components/app/Modal'
import { Page, PageHeader } from '../../components/app/Page'
import { EmptyState, ErrorState, LoadingState } from '../../components/app/states'
import { TaskSymbol } from '../../components/app/TaskSymbol'
import { ApiError, api, errorMessage } from '../../lib/api'
import { endpoints } from '../../lib/endpoints'
import type { Paginated, TeacherAssignmentListItem, TeacherClassListResponse } from '../../lib/types'
import { useResource } from '../../lib/useResource'

const PAGE_SIZE = 20
type TaskTab = 'Aktif' | 'Draf' | 'Selesai'
type TaskAction = 'publish' | 'close' | 'delete'

const statusForTab: Record<TaskTab, string> = {
  Aktif: 'published',
  Draf: 'draft',
  Selesai: 'closed',
}

function actionErrorMessage(error: unknown) {
  if (error instanceof ApiError) {
    switch (error.code) {
      case 'NO_QUESTIONS': return 'Tugas belum memiliki soal. Tambahkan minimal satu soal sebelum menerbitkan.'
      case 'DEADLINE_IN_PAST': return 'Tenggat tugas sudah lewat. Ubah tenggat sebelum menerbitkan.'
      case 'ASSIGNMENT_HAS_SUBMISSIONS': return 'Tugas sudah memiliki pengerjaan dan tidak dapat dihapus atau diubah.'
      case 'ASSIGNMENT_NOT_FOUND': return 'Tugas tidak ditemukan. Muat ulang daftar.'
      case 'ASSIGNMENT_NOT_PUBLISHABLE': return 'Tugas belum memenuhi syarat untuk diterbitkan.'
      case 'ASSIGNMENT_ALREADY_PUBLISHED': return 'Tugas sudah diterbitkan.'
      case 'ASSIGNMENT_ALREADY_CLOSED': return 'Tugas sudah ditutup.'
      case 'FORBIDDEN': return 'Anda tidak memiliki akses ke tugas ini.'
      default: return error.message
    }
  }
  return errorMessage(error)
}

function taskDate(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime())
    ? 'Tidak ditentukan'
    : new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' }).format(date)
}

function ConfirmTaskAction({
  task,
  action,
  onClose,
  onDone,
}: {
  task: TeacherAssignmentListItem
  action: TaskAction
  onClose: () => void
  onDone: (action: TaskAction) => void
}) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const run = async () => {
    setBusy(true)
    setError('')
    try {
      if (action === 'publish') await api.post(endpoints.teacher.assignmentPublish(task.id))
      else if (action === 'close') await api.post(endpoints.teacher.assignmentClose(task.id))
      else await api.delete(endpoints.teacher.assignment(task.id))
      onDone(action)
    } catch (requestError) {
      setError(actionErrorMessage(requestError))
    } finally {
      setBusy(false)
    }
  }

  const heading = action === 'publish' ? 'Terbitkan tugas?' : action === 'close' ? 'Tutup tugas?' : 'Hapus draf?'
  const submitLabel = action === 'publish' ? 'Terbitkan' : action === 'close' ? 'Tutup tugas' : 'Hapus draf'

  return (
    <Modal onClose={busy ? undefined : onClose} variant="compact">
      <div className="mb-4 flex h-[42px] w-[42px] items-center justify-center rounded-[9px] bg-brand-soft text-brand"><Icon name="info" /></div>
      <h2 className="mb-[6px] mt-0 font-heading text-[18px]">{heading}</h2>
      <p className="text-[10px] leading-[1.5] text-muted">
        {action === 'publish' ? <>Soal berikut akan dikunci setelah diterbitkan: <b>{task.question_count} soal</b>. Siswa di {task.class_name} akan dapat melihat tugas ini.</> : action === 'close' ? <>Siswa tidak dapat mulai mengerjakan tugas <b>{task.title}</b> setelah ditutup.</> : <>Draf <b>{task.title}</b> akan dihapus permanen.</>}
      </p>
      {error ? <div className="mb-3 rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]" role="alert">{error}</div> : null}
      <div className="mt-5 flex justify-end gap-2">
        <Button disabled={busy} onClick={onClose} variant="secondary">Batal</Button>
        <Button disabled={busy} onClick={() => void run()} variant={action === 'delete' || action === 'close' ? 'danger' : 'primary'}>{busy ? 'Memproses...' : submitLabel}</Button>
      </div>
    </Modal>
  )
}

export function TeacherTasksPage() {
  const go = useGo()
  const [tab, setTab] = useState<TaskTab>('Aktif')
  const [classId, setClassId] = useState('')
  const [page, setPage] = useState(1)
  const [actionTask, setActionTask] = useState<TeacherAssignmentListItem | null>(null)
  const [action, setAction] = useState<TaskAction | null>(null)
  const [notice, setNotice] = useState('')
  const classes = useResource<TeacherClassListResponse>(endpoints.teacher.classes)
  const resource = useResource<Paginated<TeacherAssignmentListItem>>(
    `${endpoints.teacher.assignments}?status=${statusForTab[tab]}&class_id=${classId}&page=${page}&limit=${PAGE_SIZE}`,
  )

  const openAction = (task: TeacherAssignmentListItem, selectedAction: TaskAction) => {
    setActionTask(task)
    setAction(selectedAction)
  }
  const finishAction = (completedAction: TaskAction) => {
    const title = actionTask?.title ?? 'Tugas'
    setAction(null)
    setActionTask(null)
    if (completedAction === 'publish') {
      setTab('Aktif')
      setPage(1)
      setNotice(`${title} berhasil diterbitkan.`)
    } else if (completedAction === 'close') {
      setTab('Selesai')
      setPage(1)
      setNotice(`${title} berhasil ditutup.`)
    } else {
      setNotice(`${title} berhasil dihapus.`)
      resource.retry()
    }
  }

  return (
    <Page>
      <PageHeader action={<Button onClick={() => go(paths.teacher.create)}><Icon name="plus" size={17} /> Buat tugas</Button>} copy="Kelola tugas dan lihat status pengerjaan siswa." eyebrow="PENGAJARAN" title="Tugas" />
      {notice ? <div className="mb-3 rounded-lg border border-[#c9e1d5] bg-brand-soft px-3 py-2 text-[9px] text-brand" role="status">{notice}</div> : null}
      <div className="mb-[22px] flex items-center justify-between gap-4 max-[760px]:flex-col max-[760px]:items-stretch">
        <div className="flex items-center gap-1 overflow-x-auto">
          {(['Aktif', 'Draf', 'Selesai'] as const).map((item) => <button className={tab === item ? 'whitespace-nowrap rounded-[7px] border-0 bg-brand-soft px-[12px] py-[9px] text-[10px] font-bold text-brand' : 'whitespace-nowrap rounded-[7px] border-0 bg-transparent px-[12px] py-[9px] text-[10px] font-bold text-muted'} key={item} onClick={() => { setTab(item); setPage(1) }} type="button">{item}</button>)}
        </div>
        <label className="flex w-full max-w-[300px] items-center gap-2 rounded-lg border border-line bg-surface px-[11px] text-muted max-[760px]:max-w-none">
          <Icon name="class" size={16} />
          <select className="h-[38px] w-full border-0 bg-transparent text-[10px] outline-none" onChange={(event) => { setClassId(event.target.value); setPage(1) }} value={classId}>
            <option value="">Semua kelas</option>
            {classes.status === 'ready' ? classes.data.items.map((classroom) => <option key={classroom.id} value={classroom.id}>{classroom.name}</option>) : null}
          </select>
          {classes.status === 'error' ? <button className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-brand" onClick={classes.retry} type="button">Coba lagi</button> : null}
        </label>
      </div>
      {classes.status === 'loading' ? <LoadingState compact>Memuat pilihan kelas...</LoadingState> : null}
      {classes.status === 'error' ? <ErrorState action={<Button onClick={classes.retry} variant="secondary">Coba lagi</Button>} compact title="Pilihan kelas gagal dimuat.">{classes.error}</ErrorState> : null}
      {resource.status === 'loading' ? <LoadingState>Memuat tugas...</LoadingState> : resource.status === 'error' ? (
        <ErrorState action={<Button onClick={resource.retry} variant="secondary">Coba lagi</Button>} title="Daftar tugas gagal dimuat.">{resource.error}</ErrorState>
      ) : resource.status === 'not_found' ? (
        <ErrorState action={<Button onClick={resource.retry} variant="secondary">Coba lagi</Button>} title="Daftar tugas tidak ditemukan.">Coba muat ulang daftar tugas.</ErrorState>
      ) : resource.status === 'empty' || resource.data.items.length === 0 ? (
        <EmptyState description={classId ? 'Tidak ada tugas untuk filter kelas ini.' : 'Tugas pada status ini akan tampil di sini.'} icon="task" title="Belum ada tugas" action={<Button onClick={resource.retry} variant="secondary">Muat ulang</Button>} />
      ) : (
        <>
          <div className="grid grid-cols-3 gap-[14px] max-[1080px]:grid-cols-2 max-[760px]:grid-cols-1">
            {resource.data.items.map((task) => (
              <article className="flex min-h-[280px] flex-col rounded-[12px] border border-line bg-surface p-5" key={task.id}>
                <div className="mb-[22px] flex items-start justify-between"><TaskSymbol>{task.subject_name.slice(0, 2).toUpperCase()}</TaskSymbol><Badge tone={task.status === 'draft' ? 'neutral' : task.status === 'closed' ? 'green' : 'blue'}>{task.status === 'draft' ? 'Draf' : task.status === 'closed' ? 'Ditutup' : 'Terbit'}</Badge></div>
                <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">{`${task.class_name} · ${task.subject_name}`.toUpperCase()}</span>
                <h2 className="mb-4 mt-[5px] min-h-[45px] font-heading text-[16px] leading-[1.4]">{task.title}</h2>
                <div className="my-[3px] mb-3 grid grid-cols-2 border-y border-line py-3">
                  <span className="text-[9px] text-muted"><b className="block font-heading text-[16px] text-ink">{task.question_count}</b>Soal · {task.submission_count} pengerjaan</span>
                  <span className="text-[9px] text-muted"><b className="block font-heading text-[16px] text-ink">{task.graded_count}</b>Sudah dinilai</span>
                </div>
                <p className="flex items-center gap-[5px] text-[9px] text-muted"><Icon name="clock" size={15} /> Tenggat {taskDate(task.due_at)}</p>
                <div className="mt-auto grid gap-2">
                  <Button className="w-full" onClick={() => go(paths.teacher.taskDetail(task.id))} variant="secondary">Lihat detail <Icon name="arrow" size={16} /></Button>
                  {task.status === 'draft' ? <div className="grid grid-cols-2 gap-2"><Button onClick={() => openAction(task, 'publish')}>Terbitkan</Button><Button onClick={() => openAction(task, 'delete')} variant="ghost">Hapus draf</Button></div> : null}
                  {task.status === 'published' ? <Button onClick={() => openAction(task, 'close')} variant="danger">Tutup tugas</Button> : null}
                </div>
              </article>
            ))}
          </div>
          <div className="mt-4 flex items-center justify-between text-[9px] text-muted">
            <span>Menampilkan {resource.data.items.length} dari {resource.data.total} tugas</span>
            <div className="flex gap-2"><Button disabled={page <= 1} onClick={() => setPage((value) => value - 1)} variant="secondary">Sebelumnya</Button><span className="self-center">Halaman {resource.data.page}</span><Button disabled={page * PAGE_SIZE >= resource.data.total} onClick={() => setPage((value) => value + 1)} variant="secondary">Berikutnya</Button></div>
          </div>
        </>
      )}
      {action && actionTask ? <ConfirmTaskAction action={action} onClose={() => { setAction(null); setActionTask(null) }} onDone={finishAction} task={actionTask} /> : null}
    </Page>
  )
}
