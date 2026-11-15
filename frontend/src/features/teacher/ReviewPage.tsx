import { lazy, Suspense, useEffect, useMemo, useState } from 'react'
import { useParams, useSearchParams } from 'react-router-dom'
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
  AIReferenceListResponse,
  GradeSubmissionInput,
  Paginated,
  TeacherAnswerSummary,
  TeacherAISuggestionResponse,
  TeacherAIExplanationResponse,
  TeacherReviewAnswer,
  TeacherSimilarityItem,
  TeacherSubmissionDetail,
  TeacherSubmissionReplayEvent,
  TeacherSubmissionReplayResponse,
  TeacherSubmissionRow,
  TimelineItem,
} from '../../lib/types'
import {
  findTeacherSubmissionId,
  listAllTeacherSimilarities,
} from '../../lib/teacherSimilarity'
import { useResource } from '../../lib/useResource'

type ReviewTab =
  | 'Jawaban'
  | 'Kemiripan'
  | 'Replay'
  | 'Referensi AI'
  | 'Linimasa'
  | 'Penilaian'
type TextMark = { text: string; pasted: boolean }
type ReplayChar = { value: string; pasted: boolean }

const REPLAY_PAGE_SIZE = 5000
const NAVIGATION_PAGE_SIZE = 100
const CodeAnswerEditor = lazy(() =>
  import('../../components/app/CodeAnswerEditor').then((module) => ({
    default: module.CodeAnswerEditor,
  })),
)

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

function summaryErrorMessage(error: unknown) {
  if (error instanceof ApiError) {
    if (error.code === 'AI_TIMEOUT') return 'AI tidak menjawab, coba lagi.'
    if (error.code === 'FORBIDDEN') {
      return 'Anda tidak memiliki akses ke jawaban ini.'
    }
    if (error.code === 'NOT_FOUND' || error.code === 'ANSWER_NOT_FOUND') {
      return 'Jawaban tidak ditemukan.'
    }
  }
  return errorMessage(error)
}

function aiSuggestionErrorMessage(error: unknown) {
  if (error instanceof ApiError) {
    if (error.code === 'AI_NOT_CONFIGURED') return 'AI belum dikonfigurasi. Hubungi Admin di Pengaturan Sistem.'
    if (error.code === 'AI_TIMEOUT') return 'AI tidak menjawab, coba lagi.'
    if (error.code === 'FORBIDDEN' || error.code === 'TEACHER_SUBMISSION_FORBIDDEN') return 'Anda tidak memiliki akses untuk meminta saran nilai ini.'
    if (error.code === 'SUBMISSION_NOT_SUBMITTED') return 'Kumpulkan dulu sebelum minta saran.'
    if (error.code.startsWith('AI_')) return 'Saran AI gagal dibuat. Coba lagi atau hubungi Admin di Pengaturan Sistem.'
  }
  return errorMessage(error)
}

function aiExplanationErrorMessage(error: unknown) {
  if (error instanceof ApiError) {
    if (error.code === 'AI_NOT_CONFIGURED') return 'AI belum dikonfigurasi. Hubungi Admin di Pengaturan Sistem.'
    if (error.code === 'AI_TIMEOUT') return 'AI tidak menjawab, coba lagi.'
    if (error.code === 'CONTENT_EMPTY') return 'Isi jawaban masih kosong.'
    if (error.code === 'FORBIDDEN') return 'Anda tidak memiliki akses untuk menjelaskan jawaban ini.'
    if (error.code.startsWith('AI_')) return 'Penjelasan AI tidak tersedia saat ini. Coba lagi atau hubungi Admin di Pengaturan Sistem.'
  }
  return errorMessage(error)
}

function hasDisallowedAIWording(response: TeacherAIExplanationResponse) {
  const generatedText = [
    response.summary,
    response.explanation,
    ...response.issues.map((issue) => issue.description),
  ].join(' ')
  return /\b(curang|plagiat|menipu|terbukti)\b/i.test(generatedText)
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

function ReviewEditor({
  submission,
  submissionId,
  compareAnswerId,
}: {
  submission: TeacherSubmissionDetail
  submissionId: number
  compareAnswerId: number | null
}) {
  const go = useGo()
  const [tab, setTab] = useState<ReviewTab>(
    compareAnswerId === null ? 'Jawaban' : 'Kemiripan',
  )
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
  const [autoGradedAnswerIds, setAutoGradedAnswerIds] = useState<Set<number>>(
    () => new Set(submission.answers.filter((answer) => answer.auto_graded).map((answer) => answer.answer_id)),
  )
  const [aiSuggestion, setAiSuggestion] = useState<TeacherAISuggestionResponse | null>(null)
  const [aiSuggestionLoading, setAiSuggestionLoading] = useState(false)
  const [aiSuggestionError, setAiSuggestionError] = useState('')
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

  const replayEvidence = (answerId: number, offsetMs: number) => {
    setSelectedAnswerId(answerId)
    setJumpToMs(offsetMs)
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
      setAutoGradedAnswerIds((current) => new Set([...current, ...result.answers.map((answer) => answer.answer_id)]))
      setSaveState('dirty')
      setAutoGradeNotice(result.updated_count ? `${result.updated_count} jawaban singkat dinilai otomatis. Periksa hasil lalu simpan penilaian.` : 'Tidak ada jawaban singkat yang dapat dinilai otomatis.')
    } catch (error) {
      setSaveError(apiActionMessage(error))
    } finally {
      setAutoGrading(false)
    }
  }

  const requestAISuggestions = async () => {
    setAiSuggestionLoading(true)
    setAiSuggestionError('')
    setAiSuggestion(null)
    try {
      const response = await api.post<TeacherAISuggestionResponse>(
        endpoints.teacher.submissionAISuggestion(submissionId),
      )
      setAiSuggestion({
        ...response,
        suggestions: Array.isArray(response.suggestions) ? response.suggestions : [],
      })
    } catch (error) {
      setAiSuggestionError(aiSuggestionErrorMessage(error))
    } finally {
      setAiSuggestionLoading(false)
    }
  }

  const applyAISuggestion = (suggestion: TeacherAISuggestionResponse['suggestions'][number]) => {
    setScores((current) => ({ ...current, [suggestion.answer_id]: String(suggestion.suggested_score) }))
    setFeedback((current) => ({ ...current, [suggestion.answer_id]: suggestion.suggested_feedback ?? '' }))
    setScoreErrors((current) => ({ ...current, [suggestion.answer_id]: '' }))
    setSaveError('')
    setSaveState('dirty')
  }

  const applyAllAISuggestions = () => {
    if (!aiSuggestion) return
    setScores((current) => {
      const next = { ...current }
      for (const suggestion of aiSuggestion.suggestions) next[suggestion.answer_id] = String(suggestion.suggested_score)
      return next
    })
    setFeedback((current) => {
      const next = { ...current }
      for (const suggestion of aiSuggestion.suggestions) next[suggestion.answer_id] = suggestion.suggested_feedback ?? ''
      return next
    })
    if (aiSuggestion.general_feedback_suggestion != null) setGeneralFeedback(aiSuggestion.general_feedback_suggestion)
    setScoreErrors({})
    setSaveError('')
    setSaveState('dirty')
  }

  const tabs: ReviewTab[] = [
    'Jawaban',
    'Kemiripan',
    'Replay',
    'Referensi AI',
    'Linimasa',
    'Penilaian',
  ]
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
      <IndicatorNote compact><Icon name="info" size={15} /><span>Ringkasan dibuat otomatis dari log. Referensi AI hanya pembanding. Bukan bukti pelanggaran. Keputusan ada pada guru.</span></IndicatorNote>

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
            {answer.type === 'code' || answer.type === 'query' ? <AIExplanationPanel answer={answer} /> : null}
            <ProcessSummaryCard
              answer={answer}
              onReplay={(offsetMs) => replayEvidence(answer.answer_id, offsetMs)}
            />
          </article>
        }) : <EmptyState description="Pengerjaan ini belum memiliki jawaban." title="Tidak ada jawaban" />}
      </ContentCard> : null}

      {tab === 'Kemiripan' ? (
        <SimilarityReview
          assignmentId={submission.assignment.id}
          compareAnswerId={compareAnswerId}
          submission={submission}
        />
      ) : null}

      {tab === 'Referensi AI' ? (
        <AIReferencesPanel
          answers={submission.answers}
          assignmentId={submission.assignment.id}
        />
      ) : null}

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
        <section aria-label="Saran nilai AI" className="mb-5 rounded-xl border border-[#d9e5de] bg-[#f8fbf9] p-4">
          <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
            <div><h3 className="m-0 font-heading text-[14px]">Saran nilai (AI)</h3><p className="mb-0 mt-1 max-w-[760px] text-[9px] leading-[1.6] text-muted">Teks jawaban akan dikirim ke penyedia AI. Semua saran bisa diubah. Bukan bukti pelanggaran. Keputusan ada pada guru.</p></div>
            <Button disabled={aiSuggestionLoading} onClick={() => void requestAISuggestions()} variant="secondary">{aiSuggestionLoading ? 'Meminta saran...' : aiSuggestion ? 'Minta saran baru' : 'Saran nilai (AI)'}</Button>
          </div>
          {aiSuggestionLoading ? <LoadingState compact>Meminta saran dari server...</LoadingState> : null}
          {aiSuggestionError ? <ErrorState action={<Button disabled={aiSuggestionLoading} onClick={() => void requestAISuggestions()} variant="secondary">Coba lagi</Button>} compact title="Saran nilai tidak tersedia.">{aiSuggestionError}</ErrorState> : null}
          {aiSuggestion && !aiSuggestionLoading ? <div className="mt-3 border-t border-line pt-3">
            <div className="mb-3 flex flex-wrap items-center gap-2"><Badge tone="blue">Model: {aiSuggestion.model_used || 'Tidak ada panggilan AI (hasil otomatis)'}</Badge><span className="text-[9px] text-muted">Saran tidak mengubah nilai resmi sampai disimpan lewat form.</span><Button className="ml-auto" disabled={isGraded || aiSuggestion.suggestions.length === 0} onClick={applyAllAISuggestions} variant="secondary">Pakai semua</Button></div>
            {aiSuggestion.suggestions.length ? <div className="space-y-2">{aiSuggestion.suggestions.map((suggestion, index) => {
              const answer = answerById.get(suggestion.answer_id)
              const followsAutoGrade = suggestion.type === 'short' && (autoGradedAnswerIds.has(suggestion.answer_id) || answer?.auto_graded === true)
              return <article className="rounded-lg border border-line bg-white p-3" key={suggestion.answer_id}>
                <div className="mb-2 flex flex-wrap items-center gap-2"><b className="text-[10px]">Soal {index + 1}</b><Badge tone="blue">{questionType(suggestion.type)}</Badge><span className="ml-auto text-[10px] font-bold">Saran {suggestion.suggested_score} / {suggestion.weight}</span></div>
                <p className="mb-2 mt-0 text-[9px] font-semibold leading-[1.5]">{suggestion.question_prompt}</p>
                {followsAutoGrade ? <p className="mb-2 mt-0 text-[9px] text-brand">Dinilai otomatis oleh sistem; saran mengikuti hasil tersebut.</p> : null}
                <p className="mb-3 mt-0 whitespace-pre-wrap text-[10px] leading-[1.6]">{suggestion.suggested_feedback || 'Tidak ada saran feedback untuk soal ini.'}</p>
                <Button disabled={isGraded} onClick={() => applyAISuggestion(suggestion)} variant="secondary">Pakai saran</Button>
              </article>
            })}</div> : <EmptyState description="Server tidak mengembalikan saran untuk soal mana pun." title="Saran kosong" />}
            {aiSuggestion.general_feedback_suggestion ? <div className="mt-3 rounded-lg border border-line bg-white p-3"><b className="text-[10px]">Saran feedback umum</b><p className="mb-0 mt-2 whitespace-pre-wrap text-[10px] leading-[1.6]">{aiSuggestion.general_feedback_suggestion}</p></div> : null}
          </div> : null}
        </section>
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

function AIExplanationPanel({ answer }: { answer: TeacherReviewAnswer }) {
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [explanation, setExplanation] = useState<TeacherAIExplanationResponse | null>(null)
  const content = answer.content ?? ''
  const language = answer.type === 'query' ? 'sql' : 'python'

  const requestExplanation = async () => {
    if (content.trim().length < 5) {
      setExplanation(null)
      setError('Isi jawaban masih kosong.')
      return
    }
    setLoading(true)
    setError('')
    setExplanation(null)
    try {
      const response = await api.post<TeacherAIExplanationResponse>(
        endpoints.teacher.answerAIExplanation(answer.answer_id),
      )
      const result = {
        ...response,
        issues: Array.isArray(response.issues) ? response.issues : [],
      }
      if (hasDisallowedAIWording(result)) {
        setError('Penjelasan tidak mengikuti pedoman bahasa netral. Coba lagi.')
        return
      }
      setExplanation(result)
    } catch (requestError) {
      setError(aiExplanationErrorMessage(requestError))
    } finally {
      setLoading(false)
    }
  }

  return (
    <section className="mt-4 rounded-xl border border-line bg-surface p-4">
      <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
        <div>
          <h4 className="m-0 text-[11px]">Penjelas kode (AI)</h4>
          <p className="mb-0 mt-1 max-w-[720px] text-[9px] leading-[1.6] text-muted">
            Teks jawaban akan dikirim ke penyedia AI. Bukan bukti pelanggaran. Keputusan ada pada guru.
          </p>
        </div>
        <Button disabled={loading} onClick={() => void requestExplanation()} variant="secondary">
          {loading ? 'Meminta penjelasan...' : explanation ? 'Jelaskan lagi' : 'Jelaskan kode'}
        </Button>
      </div>
      <p className="mb-3 mt-0 text-[9px] text-muted">Kode tidak dijalankan. AI membaca teksnya saja. Bukan bukti pelanggaran.</p>

      {loading ? <LoadingState compact>Meminta penjelasan dari server...</LoadingState> : null}
      {error ? (
        <ErrorState
          action={<Button disabled={loading} onClick={() => void requestExplanation()} variant="secondary">Coba lagi</Button>}
          className="mb-3"
          compact
          title="Penjelasan tidak tersedia."
        >
          {error}
        </ErrorState>
      ) : null}

      {explanation && !loading ? (
        <div className="grid grid-cols-2 gap-3 border-t border-line pt-3 max-[760px]:grid-cols-1">
          <div>
            <span className="mb-2 block text-[9px] font-bold text-muted">JAWABAN SISWA · {language === 'sql' ? 'SQL' : 'PYTHON'}</span>
            <Suspense fallback={<LoadingState compact>Memuat editor kode...</LoadingState>}>
              <CodeAnswerEditor
                language={language}
                onChange={() => undefined}
                onDropText={() => undefined}
                onPasteText={() => undefined}
                readOnly
                value={content}
              />
            </Suspense>
          </div>
          <div className="min-w-0">
            <div className="mb-3 flex flex-wrap items-center gap-2">
              <span className="text-[9px] font-bold text-muted">PENJELASAN</span>
              <Badge tone="blue">Model: {explanation.model_used}</Badge>
            </div>
            {explanation.summary ? <p className="mb-3 mt-0 rounded-lg bg-[#f4f8f5] p-3 text-[10px] font-bold leading-[1.6]">{explanation.summary}</p> : null}
            {explanation.explanation ? <p className="whitespace-pre-wrap text-[10px] leading-[1.7]">{explanation.explanation}</p> : <EmptyState description="Server tidak mengembalikan penjelasan." title="Penjelasan kosong" />}
            <div className="mt-4 border-t border-line pt-3">
              <h5 className="mb-2 mt-0 text-[10px]">Bagian yang berpotensi perlu diperiksa</h5>
              {explanation.issues.length ? <ul className="m-0 list-disc space-y-2 pl-4 text-[10px] leading-[1.6]">{explanation.issues.map((issue, index) => <li key={`${issue.line ?? 'line'}-${index}`}>{issue.line != null ? <b>Baris {issue.line}: </b> : null}{issue.description}</li>)}</ul> : <p className="mb-0 mt-0 text-[9px] text-muted">Tidak ada bagian yang ditandai.</p>}
            </div>
          </div>
        </div>
      ) : null}
    </section>
  )
}

function ProcessSummaryCard({
  answer,
  onReplay,
}: {
  answer: TeacherReviewAnswer
  onReplay: (offsetMs: number) => void
}) {
  const summary = useResource<TeacherAnswerSummary>(
    answer.type === 'short'
      ? null
      : endpoints.teacher.answerSummary(answer.answer_id),
  )
  const [generating, setGenerating] = useState(false)
  const [generateError, setGenerateError] = useState('')

  const generate = async () => {
    setGenerating(true)
    setGenerateError('')
    try {
      await api.post<TeacherAnswerSummary>(
        endpoints.teacher.answerSummary(answer.answer_id),
      )
      summary.retry()
    } catch (error) {
      setGenerateError(summaryErrorMessage(error))
    } finally {
      setGenerating(false)
    }
  }

  return (
    <section className="mt-4 rounded-lg border border-line bg-surface p-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h4 className="m-0 text-[10px]">Ringkasan Proses</h4>
        {summary.status === 'ready' ? (
          <Button
            disabled={generating}
            onClick={() => void generate()}
            variant="secondary"
          >
            {generating ? 'Membuat ringkasan...' : 'Buat ulang'}
          </Button>
        ) : null}
      </div>

      {answer.type === 'short' ? (
        <p className="mb-0 mt-2 text-[9px] text-muted">
          Ringkasan proses tidak tersedia untuk soal jawaban singkat.
        </p>
      ) : summary.status === 'loading' ? (
        <div className="mt-2">
          <LoadingState compact>Memuat ringkasan proses...</LoadingState>
        </div>
      ) : summary.status === 'error' ? (
        <ErrorState
          action={
            <Button onClick={summary.retry} variant="secondary">
              Coba lagi
            </Button>
          }
          className="mt-2"
          compact
          title="Ringkasan gagal dimuat."
        >
          {summary.error}
        </ErrorState>
      ) : summary.status === 'ready' ? (
        <div className="mt-2">
          <p className="m-0 text-[10px] leading-[1.6]">{summary.data.summary}</p>
          <div className="mt-2 flex flex-wrap items-center gap-2">
            <Badge tone={summary.data.source === 'ai' ? 'blue' : 'neutral'}>
              {summary.data.source === 'ai'
                ? 'AI'
                : summary.data.source === 'template'
                  ? 'Templat'
                  : summary.data.source}
            </Badge>
            <Badge tone="neutral">Level: {summary.data.level}</Badge>
          </div>
          {summary.data.evidence.length ? (
            <ul className="mb-0 mt-3 space-y-1 border-t border-line pt-2">
              {summary.data.evidence.map((evidence) => (
                <li key={`${evidence.seq}-${evidence.type}`}>
                  <button
                    className="border-0 bg-transparent p-0 text-left text-[9px] font-bold text-brand hover:underline"
                    onClick={() => onReplay(evidence.offset_ms)}
                    type="button"
                  >
                    {evidence.label}
                  </button>
                </li>
              ))}
            </ul>
          ) : null}
        </div>
      ) : (
        <div className="mt-2">
          <p className="mb-2 mt-0 text-[9px] text-muted">
            Ringkasan proses belum dibuat.
          </p>
          <Button
            disabled={generating}
            onClick={() => void generate()}
            variant="secondary"
          >
            {generating ? 'Membuat ringkasan...' : 'Buat Ringkasan'}
          </Button>
        </div>
      )}
      {generateError ? (
        <div
          className="mt-2 rounded-lg bg-[#fbf0f1] p-2 text-[9px] text-[#8b4f5c]"
          role="alert"
        >
          {generateError}
        </div>
      ) : null}
    </section>
  )
}

function AIReferencesPanel({
  assignmentId,
  answers,
}: {
  assignmentId: number
  answers: TeacherReviewAnswer[]
}) {
  const [selectedQuestionId, setSelectedQuestionId] = useState(
    answers[0]?.question_id ? String(answers[0].question_id) : '',
  )
  const selectedAnswer = answers.find(
    (answer) => String(answer.question_id) === selectedQuestionId,
  )
  const referencePath =
    selectedAnswer && selectedAnswer.type !== 'short'
      ? `${endpoints.teacher.assignmentAIReferences(assignmentId)}?question_id=${selectedAnswer.question_id}`
      : null
  const references = useResource<AIReferenceListResponse>(referencePath)

  return (
    <ContentCard>
      <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
        REFERENSI AI
      </span>
      <h2 className="mb-3 mt-1 font-heading text-[18px]">Pembanding per soal</h2>
      {answers.length ? (
        <label className="mb-4 block text-[9px] font-bold text-muted">
          Pilih soal
          <select
            className="mt-1 block w-full rounded-lg border border-line bg-surface p-2 text-[10px]"
            onChange={(event) => setSelectedQuestionId(event.target.value)}
            value={selectedQuestionId}
          >
            {answers.map((answer, index) => (
              <option key={answer.question_id} value={answer.question_id}>
                Soal {index + 1} · {answer.prompt}
              </option>
            ))}
          </select>
        </label>
      ) : (
        <EmptyState
          description="Belum ada soal yang dapat ditampilkan."
          title="Daftar soal kosong"
        />
      )}

      {selectedAnswer?.type === 'short' ? (
        <div className="rounded-lg bg-[#f7f9f8] p-3 text-[10px] text-muted">
          Tidak dibuatkan referensi untuk soal jawaban singkat.
        </div>
      ) : answers.length ? references.status === 'loading' ? (
        <LoadingState>Memuat referensi AI...</LoadingState>
      ) : references.status === 'error' ? (
        <ErrorState
          action={
            <Button onClick={references.retry} variant="secondary">
              Coba lagi
            </Button>
          }
          title="Referensi AI gagal dimuat."
        >
          {references.error}
        </ErrorState>
      ) : references.status === 'ready' ? (
        (() => {
          const question = references.data.items.find(
            (item) => item.question_id === selectedAnswer?.question_id,
          )
          const items = question?.references ?? []
          if (!items.length) {
            return references.data.info ? (
              <div className="rounded-lg bg-[#f7f9f8] p-3 text-[10px] text-muted">
                {references.data.info}
              </div>
            ) : (
              <EmptyState
                description="Belum ada referensi AI untuk soal ini."
                title="Referensi kosong"
              />
            )
          }

          return (
            <div className="space-y-3">
              {items.map((item) => (
                <article
                  className="rounded-lg border border-line p-3"
                  key={`${item.provider}-${item.model}`}
                >
                  <div className="mb-2 flex flex-wrap items-center gap-2">
                    <b className="text-[10px]">
                      {item.provider} · {item.model}
                    </b>
                    <Badge tone={item.status === 'success' ? 'green' : 'amber'}>
                      {item.status === 'success' ? 'Berhasil' : 'Gagal'}
                    </Badge>
                  </div>
                  {item.status === 'success' ? (
                    <p className="m-0 whitespace-pre-wrap text-[10px] leading-[1.6]">
                      {item.content ?? 'Konten referensi tidak tersedia.'}
                    </p>
                  ) : (
                    <p className="m-0 text-[9px] text-muted">
                      {item.error_message ?? 'Referensi ini tidak berhasil dibuat.'}
                    </p>
                  )}
                </article>
              ))}
            </div>
          )
        })()
      ) : null : null}
    </ContentCard>
  )
}

type SimilaritiesState =
  | { status: 'loading' }
  | { status: 'error'; error: string }
  | { status: 'ready'; items: TeacherSimilarityItem[] }

type PartnerSubmissionState =
  | { status: 'idle'; resultId: null }
  | { status: 'loading'; resultId: number }
  | { status: 'error'; error: string; resultId: number }
  | { status: 'ready'; submission: TeacherSubmissionDetail; resultId: number }

function similarityLevelTone(level: string) {
  if (level === 'tinggi') return 'pink'
  if (level === 'sedang') return 'amber'
  if (level === 'rendah') return 'green'
  return 'neutral'
}

function MatchedAnswerText({
  content,
  parts,
}: {
  content: string
  parts: Array<{ text: string }>
}) {
  const matches: Array<{ start: number; end: number }> = []
  for (const part of parts) {
    if (!part.text) continue
    let start = 0
    while ((start = content.indexOf(part.text, start)) !== -1) {
      matches.push({ start, end: start + part.text.length })
      start += part.text.length
    }
  }
  matches.sort((left, right) => left.start - right.start || right.end - left.end)

  const segments: Array<{ text: string; matched: boolean }> = []
  let cursor = 0
  for (const match of matches) {
    if (match.start < cursor) continue
    if (match.start > cursor) {
      segments.push({ text: content.slice(cursor, match.start), matched: false })
    }
    segments.push({ text: content.slice(match.start, match.end), matched: true })
    cursor = match.end
  }
  if (cursor < content.length) {
    segments.push({ text: content.slice(cursor), matched: false })
  }
  if (!segments.length) return content

  return (
    <>
      {segments.map((segment, index) =>
        segment.matched ? (
          <mark
            className="rounded bg-[#ffe6a6] px-[1px] text-inherit"
            key={`${index}-match`}
          >
            {segment.text}
          </mark>
        ) : (
          <span key={`${index}-text`}>{segment.text}</span>
        ),
      )}
    </>
  )
}

function SimilarityReview({
  assignmentId,
  submission,
  compareAnswerId,
}: {
  assignmentId: number
  submission: TeacherSubmissionDetail
  compareAnswerId: number | null
}) {
  const [similarities, setSimilarities] = useState<SimilaritiesState>({
    status: 'loading',
  })
  const [retry, setRetry] = useState(0)
  const [selectedResultId, setSelectedResultId] = useState<number | null>(null)
  const [partnerRetry, setPartnerRetry] = useState(0)
  const [partner, setPartner] = useState<PartnerSubmissionState>({
    status: 'idle',
    resultId: null,
  })

  useEffect(() => {
    const controller = new AbortController()
    void listAllTeacherSimilarities(assignmentId, controller.signal)
      .then((items) => {
        if (!controller.signal.aborted) {
          setSimilarities({ status: 'ready', items })
        }
      })
      .catch((error: unknown) => {
        if (!controller.signal.aborted) {
          setSimilarities({ status: 'error', error: errorMessage(error) })
        }
      })
    return () => controller.abort()
  }, [assignmentId, retry])

  const studentPairs =
    similarities.status === 'ready'
      ? similarities.items.filter(
          (item) =>
            item.student_a.id === submission.student.id ||
            item.student_b.id === submission.student.id,
        )
      : []
  const linkedPair =
    compareAnswerId === null
      ? undefined
      : studentPairs.find((item) =>
          item.student_a.id === submission.student.id
            ? item.answer_id_b === compareAnswerId
            : item.answer_id_a === compareAnswerId,
        )
  const selectedPair =
    studentPairs.find((item) => item.result_id === selectedResultId) ??
    linkedPair ??
    studentPairs[0]
  const partnerStudentId = selectedPair
    ? selectedPair.student_a.id === submission.student.id
      ? selectedPair.student_b.id
      : selectedPair.student_a.id
    : null
  const selectedPairId = selectedPair?.result_id ?? null

  useEffect(() => {
    if (selectedPairId === null || partnerStudentId === null) return

    const controller = new AbortController()
    void (async () => {
      try {
        const partnerSubmissionId = await findTeacherSubmissionId(
          assignmentId,
          partnerStudentId,
          controller.signal,
        )
        if (controller.signal.aborted) return
        if (partnerSubmissionId === null) {
          throw new Error('Pengerjaan siswa pembanding tidak ditemukan.')
        }
        const detail = await api.get<TeacherSubmissionDetail>(
          endpoints.teacher.submission(partnerSubmissionId),
          { signal: controller.signal },
        )
        if (!controller.signal.aborted) {
          setPartner({
            status: 'ready',
            submission: detail,
            resultId: selectedPairId,
          })
        }
      } catch (error) {
        if (!controller.signal.aborted) {
          setPartner({
            status: 'error',
            error: errorMessage(error),
            resultId: selectedPairId,
          })
        }
      }
    })()
    return () => controller.abort()
  }, [assignmentId, partnerRetry, partnerStudentId, selectedPairId])

  const activePartner: PartnerSubmissionState =
    selectedPairId === null
      ? { status: 'idle', resultId: null }
      : partner.resultId === selectedPairId
        ? partner
        : { status: 'loading', resultId: selectedPairId }

  const currentAnswerId = selectedPair
    ? selectedPair.student_a.id === submission.student.id
      ? selectedPair.answer_id_a
      : selectedPair.answer_id_b
    : null
  const partnerAnswerId = selectedPair
    ? selectedPair.student_a.id === submission.student.id
      ? selectedPair.answer_id_b
      : selectedPair.answer_id_a
    : null
  const currentAnswer = submission.answers.find(
    (answer) => answer.answer_id === currentAnswerId,
  )
  const partnerAnswer =
    activePartner.status === 'ready'
      ? activePartner.submission.answers.find(
          (answer) => answer.answer_id === partnerAnswerId,
        )
      : undefined
  const currentName =
    selectedPair?.student_a.id === submission.student.id
      ? selectedPair.student_a.name
      : selectedPair?.student_b.name
  const partnerName =
    selectedPair?.student_a.id === submission.student.id
      ? selectedPair.student_b.name
      : selectedPair?.student_a.name

  return (
    <ContentCard>
      <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
        KEMIRIPAN JAWABAN
      </span>
      <h2 className="mb-3 mt-1 font-heading text-[18px]">
        Pasangan yang melibatkan {submission.student.name}
      </h2>
      {similarities.status === 'loading' ? (
        <LoadingState>Memuat pasangan kemiripan...</LoadingState>
      ) : similarities.status === 'error' ? (
        <ErrorState
          action={
            <Button
              onClick={() => {
                setSimilarities({ status: 'loading' })
                setRetry((value) => value + 1)
              }}
              variant="secondary"
            >
              Coba lagi
            </Button>
          }
          title="Daftar kemiripan gagal dimuat."
        >
          {similarities.error}
        </ErrorState>
      ) : studentPairs.length === 0 ? (
        <EmptyState
          description="Tidak ada pasangan di atas ambang."
          title="Tidak ada pasangan di atas ambang."
        />
      ) : (
        <>
          <div className="max-h-60 overflow-auto rounded-lg border border-line">
            <table>
              <thead>
                <tr>
                  <th>Pasangan</th>
                  <th>Soal</th>
                  <th>Skor</th>
                  <th>Level</th>
                </tr>
              </thead>
              <tbody>
                {studentPairs.map((item) => (
                  <tr
                    className={
                      item.result_id === selectedPair?.result_id
                        ? 'bg-brand-soft'
                        : undefined
                    }
                    key={item.result_id}
                  >
                    <td>
                      <button
                        aria-pressed={item.result_id === selectedPair?.result_id}
                        className="border-0 bg-transparent p-0 text-left text-[9px] font-bold text-brand"
                        onClick={() => setSelectedResultId(item.result_id)}
                        type="button"
                      >
                        {item.student_a.name} — {item.student_b.name}
                      </button>
                      {item.paste_identical ? (
                        <span className="mt-1 block">
                          <Badge tone="pink">Tempelan identik</Badge>
                        </span>
                      ) : null}
                    </td>
                    <td className="max-w-[280px]">{item.question_prompt}</td>
                    <td>{Math.round(item.score * 100)}%</td>
                    <td>
                      <Badge tone={similarityLevelTone(item.level)}>
                        {item.level}
                      </Badge>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {selectedPair ? (
            <section className="mt-4 border-t border-line pt-4">
              <div className="mb-3 flex flex-wrap items-center gap-2">
                <b className="text-[10px]">
                  Skor kemiripan {Math.round(selectedPair.score * 100)}%
                </b>
                <Badge tone={similarityLevelTone(selectedPair.level)}>
                  {selectedPair.level}
                </Badge>
                {selectedPair.paste_identical ? (
                  <Badge tone="pink">Tempelan identik</Badge>
                ) : null}
              </div>
              <h3 className="mb-3 mt-0 text-[11px]">
                {selectedPair.question_prompt}
              </h3>
              {activePartner.status === 'loading' ? (
                <LoadingState>Memuat jawaban pembanding...</LoadingState>
              ) : activePartner.status === 'error' ? (
                <ErrorState
                  action={
                    <Button
                      onClick={() => {
                        if (selectedPairId === null) return
                        setPartner({
                          status: 'loading',
                          resultId: selectedPairId,
                        })
                        setPartnerRetry((value) => value + 1)
                      }}
                      variant="secondary"
                    >
                      Coba lagi
                    </Button>
                  }
                  compact
                  title="Jawaban pembanding gagal dimuat."
                >
                  {activePartner.error}
                </ErrorState>
              ) : activePartner.status === 'ready' &&
                currentAnswer &&
                partnerAnswer ? (
                <div className="grid grid-cols-2 gap-3 max-[760px]:grid-cols-1">
                  <article className="min-w-0 rounded-lg border border-line p-3">
                    <h4 className="mb-2 mt-0 text-[10px]">{currentName}</h4>
                    <div className="whitespace-pre-wrap break-words rounded bg-[#f7f9f8] p-3 text-[10px] leading-[1.7]">
                      <MatchedAnswerText
                        content={currentAnswer.content}
                        parts={selectedPair.matched_parts}
                      />
                    </div>
                  </article>
                  <article className="min-w-0 rounded-lg border border-line p-3">
                    <h4 className="mb-2 mt-0 text-[10px]">{partnerName}</h4>
                    <div className="whitespace-pre-wrap break-words rounded bg-[#f7f9f8] p-3 text-[10px] leading-[1.7]">
                      <MatchedAnswerText
                        content={partnerAnswer.content}
                        parts={selectedPair.matched_parts}
                      />
                    </div>
                  </article>
                </div>
              ) : (
                <ErrorState compact title="Jawaban pasangan tidak ditemukan.">
                  Muat ulang halaman untuk mencoba kembali.
                </ErrorState>
              )}
            </section>
          ) : null}
        </>
      )}
      <p className="mb-0 mt-4 border-t border-line pt-3 text-[9px] leading-[1.6] text-muted">
        Perhitungan otomatis. Kode sederhana wajar mirip; mengganti nama
        variabel atau menulis ulang tidak tertangkap. Keputusan ada pada guru.
      </p>
    </ContentCard>
  )
}

export function ReviewPage() {
  const { submissionId } = useParams()
  const [searchParams] = useSearchParams()
  const id = parseRecordId(submissionId)
  const compareAnswerId = parseRecordId(searchParams.get('compare') ?? undefined)
  const resource = useResource<TeacherSubmissionDetail>(id ? endpoints.teacher.submission(id) : null)
  if (resource.status !== 'ready') return <ResourceState emptyTitle="Detail pengerjaan kosong" resource={resource} />
  return <ReviewEditor key={`${resource.data.submission_id}-${compareAnswerId ?? ''}`} submission={resource.data} submissionId={resource.data.submission_id} compareAnswerId={compareAnswerId} />
}
