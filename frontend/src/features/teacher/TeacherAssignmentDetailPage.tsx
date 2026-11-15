import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { paths, parseRecordId } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { BackLink } from '../../components/app/links'
import { Modal } from '../../components/app/Modal'
import { ContentCard, Page, PageHeader } from '../../components/app/Page'
import { EmptyState, ErrorState, LoadingState, ResourceState } from '../../components/app/states'
import { ApiError, api, errorMessage } from '../../lib/api'
import { endpoints } from '../../lib/endpoints'
import type {
  AIReferenceListResponse,
  AssignmentStatus,
  TeacherAssignmentDetail,
  TeacherMisconceptionSummary,
} from '../../lib/types'
import { useResource } from '../../lib/useResource'

type TaskAction = 'publish' | 'close' | 'delete'
type PublishReferenceResult =
  | { status: 'success' | 'failed' }
  | { status: 'unknown'; message: string }

function questionType(type: TeacherAssignmentDetail['questions'][number]['type']) {
  if (type === 'code') return 'Kode'
  if (type === 'query') return 'Query'
  if (type === 'short') return 'Jawaban Singkat'
  return 'Essay'
}

function formatDate(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? 'Tidak ditentukan' : new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' }).format(date)
}

function actionErrorMessage(error: unknown) {
  if (error instanceof ApiError) {
    switch (error.code) {
      case 'NO_QUESTIONS': return 'Tugas belum memiliki soal. Tambahkan minimal satu soal sebelum menerbitkan.'
      case 'DEADLINE_IN_PAST': return 'Tenggat tugas sudah lewat. Ubah tenggat sebelum menerbitkan.'
      case 'ASSIGNMENT_HAS_SUBMISSIONS': return 'Tugas sudah memiliki pengerjaan dan tidak dapat dihapus atau diubah.'
      case 'ASSIGNMENT_NOT_FOUND': return 'Tugas tidak ditemukan. Muat ulang halaman.'
      case 'ASSIGNMENT_NOT_PUBLISHABLE': return 'Tugas belum memenuhi syarat untuk diterbitkan.'
      case 'ASSIGNMENT_ALREADY_PUBLISHED': return 'Tugas sudah diterbitkan.'
      case 'ASSIGNMENT_ALREADY_CLOSED': return 'Tugas sudah ditutup.'
      case 'FORBIDDEN': return 'Anda tidak memiliki akses ke tugas ini.'
      default: return error.message
    }
  }
  return errorMessage(error)
}

function misconceptionErrorMessage(error: unknown) {
  if (error instanceof ApiError) {
    if (error.code === 'TOO_FEW_ANSWERS') return 'Jawaban terkumpul masih < 5. Ringkasan memerlukan sedikitnya 5 jawaban.'
    if (error.code === 'TYPE_NOT_SUPPORTED') return 'Ringkasan miskonsepsi tidak tersedia untuk tipe soal ini.'
    if (error.code === 'AI_NOT_CONFIGURED') return 'AI belum dikonfigurasi. Hubungi Admin di Pengaturan Sistem.'
    if (error.code === 'AI_TIMEOUT') return 'AI tidak menjawab, coba lagi.'
    if (error.code === 'FORBIDDEN') return 'Anda tidak memiliki akses ke tugas ini.'
    if (error.code.startsWith('AI_')) return 'Ringkasan AI tidak tersedia saat ini. Coba lagi atau hubungi Admin di Pengaturan Sistem.'
  }
  return errorMessage(error)
}

function hasDisallowedAIWording(summary: TeacherMisconceptionSummary) {
  return /\b(curang|plagiat|menipu|terbukti)\b/i.test([
    summary.summary,
    summary.suggestion,
    ...summary.patterns.map((pattern) => pattern.pattern),
  ].join(' '))
}

function MisconceptionSummaryModal({
  assignmentId,
  question,
  onClose,
}: {
  assignmentId: number
  question: TeacherAssignmentDetail['questions'][number]
  onClose: () => void
}) {
  const [result, setResult] = useState<TeacherMisconceptionSummary | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const requestSummary = async () => {
    setLoading(true)
    setError('')
    setResult(null)
    try {
      const response = await api.post<TeacherMisconceptionSummary>(
        endpoints.teacher.assignmentMisconceptionSummary(assignmentId, question.id),
      )
      const safeResponse = {
        ...response,
        patterns: Array.isArray(response.patterns) ? response.patterns : [],
      }
      if (!safeResponse.anonymized) {
        setError('Status anonimisasi tidak terkonfirmasi. Ringkasan tidak ditampilkan.')
        return
      }
      if (hasDisallowedAIWording(safeResponse)) {
        setError('Ringkasan tidak mengikuti pedoman bahasa netral. Coba lagi.')
        return
      }
      setResult(safeResponse)
    } catch (requestError) {
      setError(misconceptionErrorMessage(requestError))
    } finally {
      setLoading(false)
    }
  }

  return (
    <Modal onClose={loading ? undefined : onClose} variant="wide">
      <div className="mb-3 flex items-start justify-between gap-4">
        <div><span className="mb-1 block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">RINGKASAN MISKONSEPSI</span><h2 className="m-0 font-heading text-[18px]">Soal {question.order_no} · {questionType(question.type)}</h2><p className="mb-0 mt-2 text-[10px] leading-[1.6] text-muted">{question.prompt}</p></div>
        {!loading ? <Button onClick={onClose} variant="ghost">Tutup</Button> : null}
      </div>
      <div className="mb-3 rounded-lg border border-[#eae2cd] bg-[#f6f3ea] p-3 text-[9px] leading-[1.6] text-[#756849]">
        <p className="m-0">Teks jawaban akan dikirim ke penyedia AI. Bukan bukti pelanggaran. Keputusan ada pada guru.</p>
        <p className="mb-0 mt-1">Jawaban dikirim dalam bentuk anonim. AI membaca teks jawaban. Bukan vonis atas siswa mana pun.</p>
      </div>
      {!result && !loading && !error ? <div className="flex flex-wrap items-center justify-between gap-3"><p className="m-0 text-[9px] text-muted">Permintaan hanya dikirim setelah Anda menekan tombol ini. Tidak ada nama siswa yang ditampilkan.</p><Button onClick={() => void requestSummary()}>Buat ringkasan</Button></div> : null}
      {loading ? <LoadingState>Meminta ringkasan anonim dari server...</LoadingState> : null}
      {error ? <ErrorState action={<Button disabled={loading} onClick={() => void requestSummary()} variant="secondary">Coba lagi</Button>} title="Ringkasan tidak tersedia.">{error}</ErrorState> : null}
      {result ? <div className="space-y-4 border-t border-line pt-4">
        <div className="flex flex-wrap items-center gap-2"><Badge tone="green">Jawaban anonim</Badge><Badge tone="neutral">{result.answers_count} jawaban dibaca</Badge>{result.model_used ? <Badge tone="blue">Model: {result.model_used}</Badge> : null}</div>
        {!result.summary && result.patterns.length === 0 && !result.suggestion ? <EmptyState description="Server belum menemukan ringkasan atau pola untuk ditampilkan." title="Ringkasan kosong" /> : null}
        {result.summary ? <section><h3 className="mb-1 mt-0 text-[11px]">Ringkasan</h3><p className="m-0 whitespace-pre-wrap text-[10px] leading-[1.7]">{result.summary}</p></section> : null}
        <section><h3 className="mb-2 mt-0 text-[11px]">Pola yang berulang</h3>{result.patterns.length ? <ul className="m-0 list-disc space-y-2 pl-5 text-[10px] leading-[1.6]">{result.patterns.map((pattern, index) => <li key={`${index}-${pattern.pattern}`}>{pattern.pattern}{pattern.rough_share != null ? <span className="ml-2 text-[9px] text-muted">(sekitar {Math.round(pattern.rough_share * 100)}% jawaban)</span> : null}</li>)}</ul> : <p className="m-0 text-[9px] text-muted">Belum ada pola berulang yang ditampilkan.</p>}</section>
        {result.suggestion ? <section className="rounded-lg bg-[#f4f8f5] p-3"><h3 className="mb-1 mt-0 text-[11px]">Saran pembahasan</h3><p className="m-0 whitespace-pre-wrap text-[10px] leading-[1.7]">{result.suggestion}</p></section> : null}
      </div> : null}
    </Modal>
  )
}

function ConfirmAction({
  task,
  action,
  onClose,
  onDone,
}: {
  task: TeacherAssignmentDetail
  action: TaskAction
  onClose: () => void
  onDone: (action: TaskAction, references?: PublishReferenceResult) => void
}) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [elapsedSeconds, setElapsedSeconds] = useState(0)

  useEffect(() => {
    if (!busy || action !== 'publish' || !task.ai_reference_enabled) return
    const startedAt = Date.now()
    const timer = window.setInterval(() => {
      setElapsedSeconds(Math.floor((Date.now() - startedAt) / 1000))
    }, 1000)
    return () => window.clearInterval(timer)
  }, [action, busy, task.ai_reference_enabled])

  const run = async () => {
    setBusy(true)
    setError('')
    try {
      if (action === 'publish') {
        await api.post(endpoints.teacher.assignmentPublish(task.id))
        if (task.ai_reference_enabled) {
          try {
            const result = await api.get<AIReferenceListResponse>(
              endpoints.teacher.assignmentAIReferences(task.id),
            )
            const successCount = result.items
              .flatMap((question) => question.references)
              .filter((reference) => reference.status === 'success').length
            onDone(action, {
              status: successCount > 0 ? 'success' : 'failed',
            })
          } catch (referenceError) {
            onDone(action, {
              status: 'unknown',
              message: errorMessage(referenceError),
            })
          }
        } else {
          onDone(action)
        }
      } else {
        if (action === 'close') {
          await api.post(endpoints.teacher.assignmentClose(task.id))
        } else {
          await api.delete(endpoints.teacher.assignment(task.id))
        }
        onDone(action)
      }
    } catch (requestError) {
      setError(actionErrorMessage(requestError))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal onClose={busy ? undefined : onClose} variant="wide">
      <div className="mb-4 flex h-[42px] w-[42px] items-center justify-center rounded-[9px] bg-brand-soft text-brand"><Icon name="info" /></div>
      <h2 className="mb-[6px] mt-0 font-heading text-[18px]">{action === 'publish' ? 'Terbitkan tugas?' : action === 'close' ? 'Tutup tugas?' : 'Hapus draf?'}</h2>
      {action === 'publish' ? (
        <>
          <p className="text-[10px] leading-[1.5] text-muted">Setelah diterbitkan, isi dan bobot soal akan dikunci. Periksa daftar soal berikut:</p>
          {task.questions.length ? <ol className="my-3 max-h-[42vh] space-y-2 overflow-y-auto rounded-lg bg-[#f7f9f8] p-4 text-[10px]">
            {task.questions.map((question) => <li className="border-b border-line pb-2 last:border-0" key={question.id}><b>{question.order_no}. {questionType(question.type)} · {question.weight} poin</b><p className="mb-0 mt-1 leading-[1.5] text-muted">{question.prompt}</p></li>)}
          </ol> : <EmptyState title="Belum ada soal" description="Tambahkan soal sebelum menerbitkan tugas." />}
        </>
      ) : action === 'close' ? (
        <p className="text-[10px] leading-[1.5] text-muted">Siswa tidak dapat memulai tugas ini setelah ditutup. Pengerjaan yang sudah berjalan tetap tersimpan.</p>
      ) : (
        <p className="text-[10px] leading-[1.5] text-muted">Draf <b>{task.title}</b> akan dihapus permanen.</p>
      )}
      {action === 'publish' && busy && task.ai_reference_enabled ? (
        <div
          className="mt-3 rounded-lg bg-brand-soft p-3 text-[9px] text-brand"
          role="status"
        >
          Menerbitkan + membuat referensi AI... {elapsedSeconds} detik
          {elapsedSeconds >= 15 ? (
            <p className="mb-0 mt-1">
              Proses referensi dapat memerlukan hingga sekitar 2 menit. Silakan
              tetap menunggu.
            </p>
          ) : null}
        </div>
      ) : null}
      {error ? <div className="mt-3 rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]" role="alert">{error}</div> : null}
      <div className="mt-5 flex justify-end gap-2"><Button disabled={busy} onClick={onClose} variant="secondary">Batal</Button><Button disabled={busy || (action === 'publish' && task.questions.length === 0)} onClick={() => void run()} variant={action === 'close' || action === 'delete' ? 'danger' : 'primary'}>{busy ? action === 'publish' ? task.ai_reference_enabled ? 'Menerbitkan + membuat referensi AI...' : 'Menerbitkan tugas...' : 'Memproses...' : action === 'publish' ? 'Terbitkan' : action === 'close' ? 'Tutup tugas' : 'Hapus draf'}</Button></div>
    </Modal>
  )
}

export function TeacherAssignmentDetailPage() {
  const { assignmentId } = useParams()
  const id = parseRecordId(assignmentId)
  const go = useGo()
  const [action, setAction] = useState<TaskAction | null>(null)
  const [statusOverride, setStatusOverride] = useState<{ id: number; status: AssignmentStatus } | null>(null)
  const [notice, setNotice] = useState('')
  const [misconceptionQuestion, setMisconceptionQuestion] = useState<TeacherAssignmentDetail['questions'][number] | null>(null)
  const resource = useResource<TeacherAssignmentDetail>(id ? endpoints.teacher.assignment(id) : null)

  if (resource.status !== 'ready') return <ResourceState emptyTitle="Detail tugas kosong" resource={resource} />

  const assignment = resource.data
  const status = statusOverride?.id === assignment.id ? statusOverride.status : assignment.status
  const finishAction = (
    completed: TaskAction,
    references?: PublishReferenceResult,
  ) => {
    if (completed === 'delete') {
      go(paths.teacher.tasks)
      return
    }
    const nextStatus = completed === 'publish' ? 'published' : 'closed'
    setStatusOverride({ id: assignment.id, status: nextStatus })
    setNotice(
      completed === 'publish'
        ? references?.status === 'failed'
          ? 'Tugas terbit, tetapi referensi AI gagal dibuat.'
          : references?.status === 'unknown'
            ? `Tugas terbit, tetapi status referensi AI tidak dapat diperiksa: ${references.message}`
            : 'Tugas berhasil diterbitkan.'
        : 'Tugas berhasil ditutup.',
    )
    setAction(null)
    resource.retry()
  }

  return (
    <Page>
      <BackLink onClick={() => go(paths.teacher.tasks)}>Kembali ke Tugas</BackLink>
      {notice ? <div className="mb-3 rounded-lg border border-[#c9e1d5] bg-brand-soft px-3 py-2 text-[9px] text-brand" role="status">{notice}</div> : null}
      <PageHeader action={<Badge tone={status === 'published' ? 'blue' : status === 'closed' ? 'neutral' : 'amber'}>{status === 'published' ? 'Terbit' : status === 'closed' ? 'Ditutup' : 'Draf'}</Badge>} copy={`${assignment.class_name} · ${assignment.subject_name} · ${assignment.questions.length} soal`} eyebrow="DETAIL TUGAS" title={assignment.title} />
      <div className="grid grid-cols-[1fr_320px] gap-[18px] max-[1080px]:grid-cols-1">
        <main className="flex flex-col gap-4">
          <ContentCard>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">RINGKASAN</span>
            <h2 className="mb-3 mt-1 font-heading text-[18px]">Informasi tugas</h2>
            <div className="my-[15px] grid grid-cols-3 gap-[10px] border-y border-line py-[15px]">
              {[['Status', status === 'draft' ? 'Draf' : status === 'closed' ? 'Ditutup' : 'Terbit'], ['Tenggat', formatDate(assignment.due_at)], ['Pengerjaan', `${assignment.submissions.length}`]].map(([label, value]) => <span key={label}><small className="block text-[8px] text-muted">{label}</small><b className="mt-[3px] block text-[10px]">{value}</b></span>)}
            </div>
            <p className="mb-0 text-[12px] leading-[1.7] text-[#53625b]">{assignment.instructions || 'Tidak ada instruksi tambahan.'}</p>
          </ContentCard>
          <ContentCard>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">DAFTAR SOAL {status === 'draft' ? '' : '· TERKUNCI'}</span>
            <h2 className="mb-3 mt-1 font-heading text-[18px]">{assignment.questions.length} soal · Total {assignment.questions.reduce((total, question) => total + question.weight, 0)} poin</h2>
            {assignment.questions.length ? <div>{assignment.questions.map((question) => <article className="flex items-start gap-[14px] border-t border-line py-4 last:pb-0" key={question.id}><span className="flex h-[30px] w-[30px] shrink-0 items-center justify-center rounded-[7px] bg-[#f0f4f2] font-heading text-[11px] font-extrabold">{question.order_no}</span><div className="flex-1"><div className="flex items-center justify-between gap-[10px] text-[11px] text-muted"><Badge tone="blue">{questionType(question.type)}</Badge><b>{question.weight} poin</b></div><p className="mb-0 mt-2 text-[11px] leading-[1.55]">{question.prompt}</p>{(status === 'published' || status === 'closed') && question.type !== 'short' ? <Button className="mt-2 min-h-[32px] px-3 text-[9px]" onClick={() => setMisconceptionQuestion(question)} variant="secondary">Ringkasan miskonsepsi</Button> : null}</div></article>)}</div> : <EmptyState description="Belum ada soal yang ditambahkan ke tugas ini." title="Daftar soal kosong" />}
          </ContentCard>
        </main>
        <aside className="flex h-max flex-col gap-2 rounded-[11px] border border-line bg-surface p-[23px]">
          <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">AKSI TUGAS</span>
          <Button className="w-full" onClick={() => go(paths.teacher.monitoring(assignment.id))} variant="secondary">Buka Monitoring</Button>
          {status === 'draft' ? <>
            <Button className="w-full" onClick={() => go(paths.teacher.edit(assignment.id))} variant="secondary">Edit draf</Button>
            <Button className="w-full" onClick={() => setAction('publish')}>Terbitkan tugas</Button>
            <Button className="w-full" onClick={() => setAction('delete')} variant="danger">Hapus draf</Button>
          </> : null}
          {status === 'published' ? <Button className="w-full" onClick={() => setAction('close')} variant="danger">Tutup tugas</Button> : null}
          {status === 'closed' ? <p className="text-[9px] leading-[1.5] text-muted">Tugas ini sudah ditutup. Status dan isi tugas hanya dapat dilihat.</p> : null}
          {status === 'published' ? <p className="text-[8px] leading-[1.5] text-muted">Soal dan bobot terkunci setelah tugas diterbitkan.</p> : null}
        </aside>
      </div>
      {action ? <ConfirmAction action={action} onClose={() => setAction(null)} onDone={finishAction} task={assignment} /> : null}
      {misconceptionQuestion ? <MisconceptionSummaryModal assignmentId={assignment.id} onClose={() => setMisconceptionQuestion(null)} question={misconceptionQuestion} /> : null}
    </Page>
  )
}
