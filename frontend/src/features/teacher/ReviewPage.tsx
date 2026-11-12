import { useEffect, useMemo, useState } from 'react'
import { useParams } from 'react-router-dom'
import { parseRecordId, paths } from '../../app/paths'
import type { IndicatorLevel } from '../../app/types'
import { useGo } from '../../app/useGo'
import { Badge, LevelBadge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { IndicatorNote } from '../../components/app/IndicatorNote'
import { BackLink } from '../../components/app/links'
import { ContentCard, Page } from '../../components/app/Page'
import { EmptyState, ErrorState, LoadingState, ResourceState } from '../../components/app/states'
import { ApiError, api, errorMessage } from '../../lib/api'
import { endpoints } from '../../lib/endpoints'
import type {
  GradeSubmissionInput,
  Paginated,
  TeacherSubmissionDetail,
  TeacherSubmissionReplayEvent,
  TeacherSubmissionReplayResponse,
  TeacherSubmissionRow,
  TimelineItem,
} from '../../lib/types'
import { useResource } from '../../lib/useResource'

type ReviewTab = 'Jawaban' | 'Replay' | 'Linimasa' | 'Penilaian'
type TextMark = { text: string; pasted: boolean }
type ReplayChar = { value: string; pasted: boolean }

const REPLAY_PAGE_SIZE = 5000
const NAVIGATION_PAGE_SIZE = 100

function questionType(type: TeacherSubmissionDetail['answers'][number]['type']) {
  if (type === 'code') return 'Kode'
  if (type === 'query') return 'Query'
  if (type === 'short') return 'Jawaban Singkat'
  return 'Essay'
}

function levelLabel(level: string): IndicatorLevel {
  if (level === 'tinggi') return 'Tinggi'
  if (level === 'sedang') return 'Sedang'
  return 'Rendah'
}

function formatDate(value: string | null) {
  if (!value) return 'Belum dikumpulkan'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? 'Belum dikumpulkan' : new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' }).format(date)
}

function formatTime(milliseconds: number) {
  const seconds = Math.max(0, Math.floor(milliseconds / 1000))
  return `${Math.floor(seconds / 60).toString().padStart(2, '0')}:${(seconds % 60).toString().padStart(2, '0')}`
}

function payloadObject(payload: unknown): Record<string, unknown> {
  if (payload && typeof payload === 'object' && !Array.isArray(payload)) return payload as Record<string, unknown>
  if (typeof payload === 'string') {
    try {
      const parsed: unknown = JSON.parse(payload)
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) return parsed as Record<string, unknown>
    } catch {
      return {}
    }
  }
  return {}
}

function eventPayload(event: TeacherSubmissionReplayEvent) {
  return payloadObject(event.payload)
}

function replayChars(events: TeacherSubmissionReplayEvent[], throughMs = Number.POSITIVE_INFINITY): ReplayChar[] {
  const chars: ReplayChar[] = []
  const ordered = [...events].sort((a, b) => a.client_offset_ms - b.client_offset_ms || a.seq - b.seq)
  for (const event of ordered) {
    if (event.client_offset_ms > throughMs) break
    const payload = eventPayload(event)
    const positionValue = payload.position
    const position = typeof positionValue === 'number' && Number.isFinite(positionValue)
      ? Math.max(0, Math.min(chars.length, Math.trunc(positionValue)))
      : chars.length
    if (event.type === 'delete') {
      const length = typeof payload.length === 'number' && Number.isFinite(payload.length) ? Math.max(0, Math.trunc(payload.length)) : 0
      chars.splice(position, length)
      continue
    }
    if (event.type !== 'type' && event.type !== 'paste' && event.type !== 'drop') continue
    if (typeof payload.text !== 'string') continue
    const pasted = event.type === 'paste' || event.type === 'drop'
    chars.splice(position, 0, ...payload.text.split('').map((value) => ({ value, pasted })))
  }
  return chars
}

function textMarks(chars: ReplayChar[]): TextMark[] {
  const marks: TextMark[] = []
  for (const char of chars) {
    const last = marks[marks.length - 1]
    if (last?.pasted === char.pasted) last.text += char.value
    else marks.push({ text: char.value, pasted: char.pasted })
  }
  return marks
}

function MarkedText({ marks, empty = 'Tidak ada aktivitas teks yang dapat diputar.' }: { marks: TextMark[]; empty?: string }) {
  if (!marks.length) return <span className="text-muted">{empty}</span>
  return <>{marks.map((mark, index) => mark.pasted
    ? <mark className="rounded bg-[#ffe6a6] px-[1px] text-inherit" key={`${index}-paste`}>{mark.text}</mark>
    : <span key={`${index}-type`}>{mark.text}</span>)}</>
}

function replayEventLabel(event: TeacherSubmissionReplayEvent) {
  if (event.type === 'type') return 'Mengetik'
  if (event.type === 'paste') return 'Menempel teks'
  if (event.type === 'drop') return 'Menjatuhkan teks'
  if (event.type === 'delete') return 'Menghapus teks'
  if (event.type === 'question_switch') return 'Berpindah soal'
  if (event.type === 'tab_hidden') return 'Meninggalkan tab'
  if (event.type === 'tab_visible') return 'Kembali ke tab'
  if (event.type === 'blur') return 'Jendela tidak fokus'
  if (event.type === 'focus') return 'Fokus kembali'
  if (event.type === 'submit') return 'Mengumpulkan tugas'
  if (event.type === 'session_start') return 'Pengerjaan dimulai'
  return String(event.type).replaceAll('_', ' ')
}

function apiActionMessage(error: unknown) {
  if (error instanceof ApiError) {
    if (error.code === 'SCORE_EXCEEDS_WEIGHT') return 'Nilai tidak boleh melebihi bobot soal.'
    if (error.code === 'INVALID_SCORE') return 'Masukkan nilai berupa angka nol atau lebih.'
    if (error.code === 'SUBMISSION_ALREADY_GRADED') return 'Pengerjaan ini sudah dinilai. Muat ulang untuk melihat nilai terbaru.'
    if (error.code === 'SUBMISSION_NOT_SUBMITTED') return 'Nilai hanya dapat disimpan setelah siswa mengumpulkan tugas.'
    if (error.code === 'TEACHER_SUBMISSION_FORBIDDEN' || error.code === 'FORBIDDEN') return 'Anda tidak memiliki akses untuk meninjau pengerjaan ini.'
  }
  return errorMessage(error)
}

function useSubmissionNavigation(assignmentId: number, submissionId: number) {
  const [state, setState] = useState<{ status: 'loading' } | { status: 'error'; error: string } | { status: 'ready'; page: number; totalPages: number; rows: TeacherSubmissionRow[] }>({ status: 'loading' })
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    const load = async () => {
      setState({ status: 'loading' })
      try {
        let page = 1
        let totalPages = 1
        let currentPage: Paginated<TeacherSubmissionRow> | null = null
        do {
          const query = new URLSearchParams({ page: String(page), limit: String(NAVIGATION_PAGE_SIZE) })
          currentPage = await api.get<Paginated<TeacherSubmissionRow>>(`${endpoints.teacher.assignmentSubmissions(assignmentId)}?${query}`, { signal: controller.signal })
          totalPages = Math.max(1, Math.ceil(currentPage.total / NAVIGATION_PAGE_SIZE))
          if (currentPage.items.some((row) => row.submission_id === submissionId) || page >= totalPages) break
          page += 1
        } while (!controller.signal.aborted)
        if (controller.signal.aborted) return
        setState({ status: 'ready', page, totalPages, rows: currentPage?.items ?? [] })
      } catch (error) {
        if (!controller.signal.aborted) setState({ status: 'error', error: errorMessage(error) })
      }
    }
    void load()
    return () => controller.abort()
  }, [assignmentId, submissionId, attempt])

  return { ...state, retry: () => setAttempt((value) => value + 1) }
}

function ReviewEditor({ submission, submissionId }: { submission: TeacherSubmissionDetail; submissionId: number }) {
  const go = useGo()
  const [tab, setTab] = useState<ReviewTab>('Jawaban')
  const [selectedAnswerId, setSelectedAnswerId] = useState<number | null>(null)
  const [replayData, setReplayData] = useState<TeacherSubmissionReplayResponse | null>(null)
  const [replayLoading, setReplayLoading] = useState(false)
  const [replayError, setReplayError] = useState('')
  const [replayAttempt, setReplayAttempt] = useState(0)
  const [playheadMs, setPlayheadMs] = useState(0)
  const [playing, setPlaying] = useState(false)
  const [speed, setSpeed] = useState(1)
  const [jumpToMs, setJumpToMs] = useState<number | null>(null)
  const [timelineRetry, setTimelineRetry] = useState(0)
  const navigation = useSubmissionNavigation(submission.assignment.id, submissionId)
  const timelinePath = tab === 'Linimasa'
    ? `${endpoints.teacher.submissionTimeline(submissionId)}?retry=${timelineRetry}`
    : null
  const timeline = useResource<{ items: TimelineItem[] }>(timelinePath)
  const [scores, setScores] = useState<Record<number, string>>(() => Object.fromEntries(submission.answers.map((answer) => [answer.answer_id, answer.score == null ? '' : String(answer.score)])))
  const [feedback, setFeedback] = useState<Record<number, string>>(() => Object.fromEntries(submission.answers.map((answer) => [answer.answer_id, answer.feedback ?? ''])))
  const [generalFeedback, setGeneralFeedback] = useState(submission.general_feedback ?? '')
  const [saveState, setSaveState] = useState<'idle' | 'dirty' | 'saving' | 'saved' | 'error'>('idle')
  const [saveError, setSaveError] = useState('')
  const [scoreErrors, setScoreErrors] = useState<Record<number, string>>({})
  const [gradeResult, setGradeResult] = useState<{ total_score: number; graded_at: string } | null>(null)
  const [autoGrading, setAutoGrading] = useState(false)
  const [autoGradeNotice, setAutoGradeNotice] = useState('')
  const [lastSavedAt, setLastSavedAt] = useState<string | null>(null)

  const loadReplay = async (signal: AbortSignal) => {
    setReplayLoading(true)
    setReplayError('')
    try {
      const events: TeacherSubmissionReplayEvent[] = []
      let afterSeq = 0
      let first: TeacherSubmissionReplayResponse | null = null
      let hasMore = true
      while (hasMore && !signal.aborted) {
        const query = new URLSearchParams({ after_seq: String(afterSeq), limit: String(REPLAY_PAGE_SIZE) })
        const page = await api.get<TeacherSubmissionReplayResponse>(`${endpoints.teacher.submissionReplay(submissionId)}?${query}`, { signal })
        if (!first) first = page
        events.push(...page.events)
        hasMore = page.has_more
        const lastSeq = page.events[page.events.length - 1]?.seq
        if (!lastSeq || lastSeq <= afterSeq) break
        afterSeq = lastSeq
      }
      if (!signal.aborted && first) setReplayData({ ...first, events, has_more: false })
    } catch (error) {
      if (!signal.aborted) setReplayError(errorMessage(error))
    } finally {
      if (!signal.aborted) setReplayLoading(false)
    }
  }

  useEffect(() => {
    if (tab !== 'Jawaban' && tab !== 'Replay') return
    if (replayData && replayAttempt === 0) return
    const controller = new AbortController()
    void loadReplay(controller.signal)
    return () => controller.abort()
    // reload is controlled by tab, submission, and an explicit retry counter.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [tab, submissionId, replayAttempt])

  const replayAnswers = replayData?.answers ?? []
  const selectedReplayAnswer = replayAnswers.find((answer) => answer.answer_id === selectedAnswerId) ?? replayAnswers[0]
  const selectedReplayEvents = useMemo(() => replayData?.events.filter((event) => event.answer_id === selectedReplayAnswer?.answer_id) ?? [], [replayData, selectedReplayAnswer?.answer_id])
  const replayDuration = Math.max(0, ...selectedReplayEvents.map((event) => event.client_offset_ms))
  const currentReplayMarks = useMemo(() => textMarks(replayChars(selectedReplayEvents, playheadMs)), [selectedReplayEvents, playheadMs])
  const answerById = useMemo(() => new Map(submission.answers.map((answer) => [answer.answer_id, answer])), [submission.answers])
  const isGraded = submission.status === 'graded' || gradeResult != null

  useEffect(() => {
    if (!playing) return
    const timer = window.setInterval(() => {
      setPlayheadMs((current) => {
        const next = current + 80 * speed
        if (next >= replayDuration) {
          setPlaying(false)
          return replayDuration
        }
        return next
      })
    }, 80)
    return () => window.clearInterval(timer)
  }, [playing, replayDuration, speed])

  useEffect(() => {
    if (jumpToMs == null || !replayData) return
    setPlayheadMs(Math.min(Math.max(0, jumpToMs), replayDuration))
    setPlaying(false)
    setJumpToMs(null)
  }, [jumpToMs, replayData, replayDuration])

  const openSubmission = (row: TeacherSubmissionRow | undefined) => {
    if (row?.submission_id) go(paths.teacher.review(row.submission_id))
  }

  const navigateNeighbor = async (direction: -1 | 1) => {
    if (navigation.status !== 'ready') return
    const candidates = navigation.rows.filter((row) => row.submission_id != null)
    const candidateIndex = candidates.findIndex((row) => row.submission_id === submissionId)
    const targetIndex = candidateIndex + direction
    if (targetIndex >= 0 && targetIndex < candidates.length) {
      openSubmission(candidates[targetIndex])
      return
    }
    const nextPage = navigation.page + direction
    if (nextPage < 1 || nextPage > navigation.totalPages) return
    try {
      const query = new URLSearchParams({ page: String(nextPage), limit: String(NAVIGATION_PAGE_SIZE) })
      const result = await api.get<Paginated<TeacherSubmissionRow>>(`${endpoints.teacher.assignmentSubmissions(submission.assignment.id)}?${query}`)
      const nextRows = result.items.filter((row) => row.submission_id != null)
      const target = direction < 0 ? nextRows[nextRows.length - 1] : nextRows[0]
      openSubmission(target)
    } catch {
      navigation.retry()
    }
  }

  const timelineItems = timeline.status === 'ready' ? timeline.data.items : []
  const onTimelineItem = (item: TimelineItem) => {
    const eventTime = new Date(item.at).getTime()
    const matchingEvents = replayData?.events.filter((event) => event.type === item.type && (item.answer_id == null || event.answer_id === item.answer_id)) ?? []
    const closestEvent = matchingEvents.reduce<TeacherSubmissionReplayEvent | undefined>((closest, event) => {
      if (!closest) return event
      return Math.abs(new Date(event.created_at).getTime() - eventTime) < Math.abs(new Date(closest.created_at).getTime() - eventTime) ? event : closest
    }, undefined)
    setSelectedAnswerId(item.answer_id)
    setJumpToMs(closestEvent?.client_offset_ms ?? 0)
    setTab('Replay')
  }

  const saveGrades = async () => {
    const nextErrors: Record<number, string> = {}
    const answers: GradeSubmissionInput['answers'] = []
    for (const answer of submission.answers) {
      const value = scores[answer.answer_id]?.trim() ?? ''
      const score = Number(value)
      if (!value || !Number.isFinite(score) || score < 0) nextErrors[answer.answer_id] = 'Masukkan nilai nol atau lebih.'
      else if (score > answer.weight) nextErrors[answer.answer_id] = `Maksimal ${answer.weight} poin.`
      else answers.push({ answer_id: answer.answer_id, score, feedback: feedback[answer.answer_id]?.trim() || null })
    }
    setScoreErrors(nextErrors)
    if (Object.keys(nextErrors).length) {
      setSaveError('Periksa nilai pada soal yang ditandai.')
      setSaveState('error')
      return
    }

    setSaveState('saving')
    setSaveError('')
    try {
      const result = await api.put<{ total_score: number; graded_at: string }>(endpoints.teacher.submissionGrade(submissionId), {
        answers,
        general_feedback: generalFeedback.trim() || null,
      })
      setGradeResult(result)
      setSaveState('saved')
      setLastSavedAt(new Date().toISOString())
    } catch (error) {
      setSaveError(apiActionMessage(error))
      setSaveState('error')
    }
  }

  const runAutoGrade = async () => {
    setAutoGrading(true)
    setAutoGradeNotice('')
    setSaveError('')
    try {
      const result = await api.post<{ updated_count: number; answers: Array<{ answer_id: number; score: number; feedback: string | null }> }>(endpoints.teacher.submissionAutoGrade(submissionId))
      setScores((current) => {
        const next = { ...current }
        for (const answer of result.answers) next[answer.answer_id] = String(answer.score)
        return next
      })
      setFeedback((current) => {
        const next = { ...current }
        for (const answer of result.answers) next[answer.answer_id] = answer.feedback ?? ''
        return next
      })
      setSaveState('dirty')
      setAutoGradeNotice(result.updated_count ? `${result.updated_count} jawaban singkat dinilai otomatis. Periksa hasil lalu simpan penilaian.` : 'Tidak ada jawaban singkat yang dapat dinilai otomatis.')
    } catch (error) {
      setSaveError(apiActionMessage(error))
    } finally {
      setAutoGrading(false)
    }
  }

  const tabs: ReviewTab[] = ['Jawaban', 'Replay', 'Linimasa', 'Penilaian']
  const currentStudents = navigation.status === 'ready' ? navigation.rows.filter((row) => row.submission_id != null) : []
  const currentStudentIndex = currentStudents.findIndex((row) => row.submission_id === submissionId)
  const hasPrevious = currentStudentIndex > 0 || (navigation.status === 'ready' && navigation.page > 1)
  const hasNext = (currentStudentIndex >= 0 && currentStudentIndex < currentStudents.length - 1) || (navigation.status === 'ready' && navigation.page < navigation.totalPages)

  return (
    <Page className="max-w-[1200px]">
      <BackLink onClick={() => go(paths.teacher.monitoring(submission.assignment.id))}>Kembali ke Monitoring</BackLink>
      <div className="mb-[22px] flex items-end justify-between gap-5 max-[760px]:flex-col max-[760px]:items-start">
        <div><span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">TINJAU JAWABAN</span><h1 className="mb-1 mt-0 font-heading text-[29px] tracking-[-0.04em]">{submission.student.name}</h1><p className="m-0 text-[11px] text-muted">{submission.assignment.title} · {submission.assignment.class_name}</p></div>
        <div className="flex items-center gap-[9px]"><Badge tone={isGraded ? 'green' : 'blue'}>{isGraded ? 'Sudah Dinilai' : 'Sudah Submit'}</Badge><span className="text-[9px] text-muted">Dikumpulkan {formatDate(submission.submitted_at)}</span><LevelBadge level={levelLabel(submission.level)} /></div>
      </div>
      <IndicatorNote compact><Icon name="info" size={15} /><span>Dibuat otomatis dari log. Bukan bukti pelanggaran. Keputusan ada pada guru. {submission.level_reason}</span></IndicatorNote>

      <div className="my-4 grid grid-cols-4 gap-3 max-[760px]:grid-cols-2">
        {[
          ['Rasio teks ditempel', `${Math.round(submission.metrics.paste_ratio * 100)}%`],
          ['Jumlah tempelan', String(submission.metrics.paste_count)],
          ['Kecepatan mengetik', `${Math.round(submission.metrics.typing_cpm)} karakter/menit`],
          ['Keluar tab', `${submission.metrics.tab_leaves} kali`],
        ].map(([label, value]) => <article className="rounded-[10px] border border-line bg-surface p-4" key={label}><span className="block text-[9px] text-muted">{label}</span><b className="mt-1 block font-heading text-[17px]">{value}</b></article>)}
      </div>

      <div className="mb-4 flex items-center justify-between gap-3">
        <div aria-label="Bagian tinjau" className="flex flex-wrap gap-1 rounded-[8px] bg-[#f0f3f1] p-1" role="tablist">
          {tabs.map((item) => <button aria-selected={tab === item} className={tab === item ? 'rounded-[6px] border-0 bg-white px-3 py-2 text-[10px] font-bold text-brand shadow-sm' : 'rounded-[6px] border-0 bg-transparent px-3 py-2 text-[10px] font-bold text-muted'} key={item} onClick={() => setTab(item)} role="tab" type="button">{item}</button>)}
        </div>
        <div className="flex items-center gap-2">
          <Button disabled={navigation.status !== 'ready' || !hasPrevious} onClick={() => void navigateNeighbor(-1)} variant="secondary"><Icon name="arrow" size={15} /> Sebelumnya</Button>
          <Button disabled={navigation.status !== 'ready' || !hasNext} onClick={() => void navigateNeighbor(1)} variant="secondary">Berikutnya <Icon name="arrow" size={15} /></Button>
        </div>
      </div>

      {navigation.status === 'error' ? <ErrorState action={<Button onClick={navigation.retry} variant="secondary">Coba lagi</Button>} compact title="Navigasi siswa gagal dimuat.">{navigation.error}</ErrorState> : null}

      {tab === 'Jawaban' ? <ContentCard>
        <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">JAWABAN SISWA</span><h2 className="mb-3 mt-1 font-heading text-[18px]">{submission.answers.length} jawaban</h2>
        {replayLoading ? <LoadingState compact>Memuat event untuk menyorot tempelan...</LoadingState> : null}
        {replayError ? <ErrorState action={<Button onClick={() => setReplayAttempt((value) => value + 1)} variant="secondary">Coba lagi</Button>} compact title="Sorotan tempelan gagal dimuat.">{replayError}</ErrorState> : null}
        {submission.answers.length ? submission.answers.map((answer, index) => {
          const events = replayData?.events.filter((event) => event.answer_id === answer.answer_id) ?? []
          const marks = textMarks(replayChars(events))
          const reconstructed = marks.map((mark) => mark.text).join('')
          const canHighlight = answer.type !== 'short' && events.length > 0 && reconstructed === (answer.content ?? '')
          return <article className="border-t border-line py-4 last:pb-0" key={answer.answer_id}>
            <div className="mb-2 flex items-center gap-2"><span className="font-heading text-[9px] font-extrabold tracking-[0.12em] text-brand">SOAL {index + 1}</span><Badge tone="blue">{questionType(answer.type)}</Badge><b className="ml-auto text-[9px] text-muted">{answer.weight} poin</b></div>
            <h3 className="mb-3 mt-1 font-heading text-[14px] leading-[1.5]">{answer.prompt}</h3>
            <div className="whitespace-pre-wrap rounded-lg bg-[#f7f9f8] p-4 text-[11px] leading-[1.7]">{canHighlight ? <MarkedText marks={marks} empty={answer.content || 'Tidak ada jawaban.'} /> : answer.content || 'Tidak ada jawaban.'}</div>
            {canHighlight ? <small className="mt-1 block text-[8px] text-muted">Sorotan kuning menandai teks yang ditempel/dijatuhkan berdasarkan event.</small> : null}
            {answer.feedback ? <p className="mb-0 mt-3 text-[10px] text-muted">Feedback tersimpan: {answer.feedback}</p> : null}
          </article>
        }) : <EmptyState description="Pengerjaan ini belum memiliki jawaban." title="Tidak ada jawaban" />}
      </ContentCard> : null}

      {tab === 'Replay' ? <ContentCard>
        <div className="mb-3 flex flex-wrap items-end justify-between gap-3"><div><span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">REPLAY EVENT</span><h2 className="mb-0 mt-1 font-heading text-[18px]">Putar ulang aktivitas</h2></div>
          {replayData?.answers.length ? <label className="text-[9px] font-bold text-muted">Soal<select className="mt-1 block h-9 min-w-[200px] rounded-lg border border-line bg-surface px-2 text-[10px]" onChange={(event) => { setSelectedAnswerId(Number(event.target.value)); setPlayheadMs(0); setPlaying(false) }} value={selectedReplayAnswer?.answer_id ?? ''}>{replayData.answers.map((item, index) => <option key={item.answer_id} value={item.answer_id}>Soal {index + 1} · {questionType(answerById.get(item.answer_id)?.type ?? 'essay')}</option>)}</select></label> : null}
        </div>
        {replayLoading ? <LoadingState>Memuat event replay...</LoadingState> : replayError ? <ErrorState action={<Button onClick={() => setReplayAttempt((value) => value + 1)} variant="secondary">Coba lagi</Button>} title="Replay gagal dimuat.">{replayError}</ErrorState> : replayData?.replay_unavailable || !replayData?.answers.length ? <EmptyState description="Tidak ada soal yang mendukung replay untuk pengerjaan ini." title="Replay tidak tersedia" /> : <>
          <div className="mb-3 flex flex-wrap items-center gap-2"><Button onClick={() => { if (playheadMs >= replayDuration) setPlayheadMs(0); setPlaying((value) => !value) }} variant="secondary"><Icon name={playing ? 'pause' : 'play'} size={16} /> {playing ? 'Jeda' : 'Putar'}</Button><label className="text-[9px] text-muted">Kecepatan<select className="ml-2 rounded border border-line bg-surface p-1 text-[9px]" onChange={(event) => setSpeed(Number(event.target.value))} value={speed}>{[0.5, 1, 2, 4].map((value) => <option key={value} value={value}>{value}×</option>)}</select></label><span className="ml-auto text-[9px] tabular-nums text-muted">{formatTime(playheadMs)} / {formatTime(replayDuration)}</span></div>
          <input aria-label="Posisi replay" className="mb-4 w-full accent-brand" max={Math.max(1, replayDuration)} min="0" onChange={(event) => { setPlayheadMs(Number(event.target.value)); setPlaying(false) }} type="range" value={Math.min(playheadMs, replayDuration)} />
          <div className="mb-4 min-h-[170px] whitespace-pre-wrap rounded-lg border border-line bg-[#f7f9f8] p-4 font-mono text-[11px] leading-[1.7]"><MarkedText marks={currentReplayMarks} /></div>
          <div className="max-h-[240px] overflow-y-auto rounded-lg border border-line">
            {selectedReplayEvents.length ? selectedReplayEvents.map((event) => <button className="flex w-full items-center gap-3 border-0 border-b border-line bg-surface px-3 py-2 text-left last:border-0 hover:bg-[#f7f9f8]" key={`${event.seq}-${event.answer_id ?? 'session'}`} onClick={() => { setPlayheadMs(event.client_offset_ms); setPlaying(false) }} type="button"><time className="w-12 shrink-0 text-[9px] tabular-nums text-muted">{formatTime(event.client_offset_ms)}</time><span className="text-[9px] font-bold">{replayEventLabel(event)}</span><span className="truncate text-[8px] text-muted">{String(eventPayload(event).text ?? '')}</span></button>) : <p className="p-3 text-[9px] text-muted">Belum ada event untuk soal ini.</p>}
          </div>
        </>}
      </ContentCard> : null}

      {tab === 'Linimasa' ? <ContentCard>
        <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">LINIMASA SESI</span><h2 className="mb-3 mt-1 font-heading text-[18px]">Aktivitas pengerjaan</h2>
        {timeline.status === 'loading' ? <LoadingState>Memuat linimasa...</LoadingState> : timeline.status === 'error' ? <ErrorState action={<Button onClick={() => setTimelineRetry((value) => value + 1)} variant="secondary">Coba lagi</Button>} title="Linimasa gagal dimuat.">{timeline.error}</ErrorState> : timeline.status === 'not_found' ? <ErrorState action={<Button onClick={() => setTimelineRetry((value) => value + 1)} variant="secondary">Coba lagi</Button>} title="Linimasa tidak ditemukan.">Coba muat ulang.</ErrorState> : !timelineItems.length ? <EmptyState description="Belum ada kejadian yang bisa ditampilkan." title="Linimasa kosong" /> : <ol className="m-0 list-none p-0">{timelineItems.map((item, index) => <li className="border-l border-line pl-5 last:border-0" key={`${item.at}-${index}`}><button className="mb-2 flex w-full items-start gap-3 rounded-lg border-0 bg-transparent p-2 text-left hover:bg-[#f7f9f8]" onClick={() => onTimelineItem(item)} type="button"><span className="mt-1 h-2 w-2 shrink-0 rounded-full bg-brand" /><span className="min-w-0 flex-1"><b className="block text-[10px]">{item.label}</b><time className="mt-1 block text-[8px] text-muted">{formatDate(item.at)}</time>{item.duration_ms > 0 ? <small className="mt-1 block text-[8px] text-amber">Durasi di luar tab: {formatTime(item.duration_ms)}</small> : null}</span><Icon name="arrow" size={14} /></button></li>)}</ol>}
      </ContentCard> : null}

      {tab === 'Penilaian' ? <ContentCard>
        <div className="mb-4 flex flex-wrap items-center justify-between gap-3"><div><span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">PENILAIAN</span><h2 className="mb-0 mt-1 font-heading text-[18px]">Nilai dan feedback</h2></div><Button disabled={autoGrading || isGraded || !submission.answers.some((answer) => answer.type === 'short')} onClick={() => void runAutoGrade()} variant="secondary">{autoGrading ? 'Menilai...' : 'Nilai otomatis jawaban singkat'}</Button></div>
        {autoGradeNotice ? <div className="mb-3 rounded-lg bg-brand-soft p-3 text-[9px] text-brand" role="status">{autoGradeNotice}</div> : null}
        {submission.answers.length ? submission.answers.map((answer, index) => <article className="border-t border-line py-4" key={answer.answer_id}>
          <div className="mb-2 flex items-center gap-2"><b className="text-[10px]">Soal {index + 1}</b><Badge tone="blue">{questionType(answer.type)}</Badge>{answer.auto_graded ? <Badge tone="green">Dinilai otomatis</Badge> : null}<span className="ml-auto text-[9px] text-muted">Bobot {answer.weight}</span></div>
          <p className="mb-3 text-[10px] leading-[1.6]">{answer.prompt}</p>
          <div className="mb-3 whitespace-pre-wrap rounded-lg bg-[#f7f9f8] p-3 text-[10px] leading-[1.6]">{answer.content || 'Tidak ada jawaban.'}</div>
          <div className="grid grid-cols-[140px_1fr] gap-3 max-[760px]:grid-cols-1"><label className="text-[9px] font-bold">Nilai (maks. {answer.weight})<input className="mt-1 block h-10 w-full rounded-lg border border-line bg-surface px-3 text-[10px] disabled:bg-[#f2f4f3]" disabled={isGraded} max={answer.weight} min="0" onChange={(event) => { setScores((current) => ({ ...current, [answer.answer_id]: event.target.value })); setScoreErrors((current) => ({ ...current, [answer.answer_id]: '' })); setSaveState('dirty') }} step="any" type="number" value={scores[answer.answer_id] ?? ''} />{scoreErrors[answer.answer_id] ? <small className="mt-1 block text-danger">{scoreErrors[answer.answer_id]}</small> : null}</label><label className="text-[9px] font-bold">Feedback soal<textarea className="mt-1 block min-h-[40px] w-full rounded-lg border border-line bg-surface p-3 text-[10px] disabled:bg-[#f2f4f3]" disabled={isGraded} onChange={(event) => { setFeedback((current) => ({ ...current, [answer.answer_id]: event.target.value })); setSaveState('dirty') }} rows={2} value={feedback[answer.answer_id] ?? ''} /></label></div>
        </article>) : <EmptyState description="Pengerjaan ini belum memiliki jawaban untuk dinilai." title="Tidak ada jawaban" />}
        <label className="mt-2 block text-[9px] font-bold">Feedback umum<textarea className="mt-1 block w-full rounded-lg border border-line bg-surface p-3 text-[10px] disabled:bg-[#f2f4f3]" disabled={isGraded} onChange={(event) => { setGeneralFeedback(event.target.value); setSaveState('dirty') }} rows={3} value={generalFeedback} /></label>
        {gradeResult ? <p className="mt-3 text-[9px] text-muted" role="status">Total nilai {gradeResult.total_score} · Dinilai {formatDate(gradeResult.graded_at)}</p> : submission.total_score != null ? <p className="mt-3 text-[9px] text-muted">Total nilai tersimpan: {submission.total_score}</p> : null}
        <div className="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-line pt-4"><span className={saveState === 'error' ? 'text-[9px] text-danger' : 'text-[9px] text-muted'} role="status">{saveState === 'saving' ? 'Menyimpan...' : saveState === 'saved' ? `Tersimpan${lastSavedAt ? ` · ${formatDate(lastSavedAt)}` : ''}` : saveState === 'error' ? `Gagal menyimpan${saveError ? `: ${saveError}` : ''}` : saveState === 'dirty' ? 'Ada perubahan yang belum disimpan.' : submission.status === 'graded' ? 'Penilaian tersimpan.' : 'Belum ada perubahan.'}</span><Button disabled={isGraded || saveState === 'saving' || submission.answers.length === 0} onClick={() => void saveGrades()}>{saveState === 'saving' ? 'Menyimpan...' : 'Simpan nilai'}</Button></div>
        {saveState === 'error' && saveError ? <ErrorState compact title="Penilaian gagal disimpan.">{saveError}</ErrorState> : null}
      </ContentCard> : null}
    </Page>
  )
}

export function ReviewPage() {
  const { submissionId } = useParams()
  const id = parseRecordId(submissionId)
  const resource = useResource<TeacherSubmissionDetail>(id ? endpoints.teacher.submission(id) : null)
  if (resource.status !== 'ready') return <ResourceState emptyTitle="Detail pengerjaan kosong" resource={resource} />
  return <ReviewEditor key={resource.data.submission_id} submission={resource.data} submissionId={resource.data.submission_id} />
}
