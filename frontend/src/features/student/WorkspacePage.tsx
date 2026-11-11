import { lazy, Suspense, useCallback, useEffect, useRef, useState } from 'react'
import { useParams } from 'react-router-dom'
import { parseRecordId, paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Modal } from '../../components/app/Modal'
import { cn } from '../../lib/cn'
import { ApiError, api, errorMessage } from '../../lib/api'
import { endpoints } from '../../lib/endpoints'
import type {
  ActivityType,
  StudentSaveAnswerResponse,
  StudentSubmissionSubmitResponse,
  StudentWorkspace,
} from '../../lib/types'
import { useResource } from '../../lib/useResource'
import { EmptyState, ResourceState } from '../../components/app/states'
import { ActivityRecorder } from './activityRecorder'

const CodeAnswerEditor = lazy(() =>
  import('../../components/app/CodeAnswerEditor').then((module) => ({
    default: module.CodeAnswerEditor,
  })),
)

type SaveStatus = 'saving' | 'retrying' | 'saved' | 'error' | 'blocked'

function questionType(type: StudentWorkspace['questions'][number]['type']) {
  if (type === 'code') return 'Kode'
  if (type === 'query') return 'Query'
  if (type === 'short') return 'Jawaban Singkat'
  return 'Essay'
}

function saveErrorMessage(error: unknown) {
  if (error instanceof ApiError) {
    if (error.code === 'TIME_EXPIRED') return 'Waktu pengerjaan habis. Jawaban tidak dapat disimpan lagi.'
    if (error.code === 'SUBMISSION_LOCKED') return 'Pengumpulan sudah terkunci dan tidak dapat diubah.'
    if (error.code === 'ALREADY_SUBMITTED') return 'Tugas sudah dikumpulkan dan tidak dapat diubah.'
  }
  return errorMessage(error)
}

function submitErrorMessage(error: unknown) {
  if (error instanceof ApiError) {
    if (error.code === 'TIME_EXPIRED') return 'Waktu pengerjaan habis. Kamu tetap dapat mencoba mengumpulkan jawaban yang tersimpan.'
    if (error.code === 'SUBMISSION_LOCKED') return 'Pengumpulan sudah terkunci.'
    if (error.code === 'ALREADY_SUBMITTED') return 'Tugas sudah pernah dikumpulkan.'
  }
  return errorMessage(error)
}

function savedTime(value: string): string | null {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return null
  return new Intl.DateTimeFormat('id-ID', {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  }).format(date)
}

function textChanges(before: string, after: string) {
  let start = 0
  while (
    start < before.length &&
    start < after.length &&
    before[start] === after[start]
  ) {
    start += 1
  }

  let beforeEnd = before.length
  let afterEnd = after.length
  while (
    beforeEnd > start &&
    afterEnd > start &&
    before[beforeEnd - 1] === after[afterEnd - 1]
  ) {
    beforeEnd -= 1
    afterEnd -= 1
  }

  const changes: Array<
    | { type: 'delete'; payload: { position: number; length: number } }
    | { type: 'type'; payload: { position: number; text: string; length: number } }
  > = []
  const deletedLength = beforeEnd - start
  const insertedText = after.slice(start, afterEnd)
  if (deletedLength > 0) {
    changes.push({ type: 'delete', payload: { position: start, length: deletedLength } })
  }
  if (insertedText.length > 0) {
    changes.push({
      type: 'type',
      payload: { position: start, text: insertedText, length: insertedText.length },
    })
  }
  return changes
}

function textChunks(text: string) {
  const chunks: Array<{ text: string; offset: number }> = []
  let start = 0
  while (start < text.length) {
    let end = Math.min(start + 10000, text.length)
    if (
      end < text.length &&
      text.charCodeAt(end - 1) >= 0xd800 &&
      text.charCodeAt(end - 1) <= 0xdbff &&
      text.charCodeAt(end) >= 0xdc00 &&
      text.charCodeAt(end) <= 0xdfff
    ) {
      end -= 1
    }
    chunks.push({ text: text.slice(start, end), offset: start })
    start = end
  }
  return chunks
}

export function WorkspacePage() {
  const { submissionId } = useParams()
  const id = parseRecordId(submissionId)
  const go = useGo()
  const resource = useResource<StudentWorkspace>(
    id ? endpoints.student.submissionWorkspace(id) : null,
  )
  const loadedWorkspace = resource.status === 'ready' ? resource.data : null
  const retryWorkspaceRef = useRef(resource.retry)
  useEffect(() => {
    retryWorkspaceRef.current = resource.retry
  })
  const [editedAnswers, setEditedAnswers] = useState<{
    submissionId: number
    values: string[]
  } | null>(null)
  const [active, setActive] = useState(0)
  const [pastes, setPastes] = useState(0)
  const [leaves, setLeaves] = useState(0)
  const [activityError, setActivityError] = useState('')
  const [saveStatuses, setSaveStatuses] = useState<Record<number, SaveStatus>>({})
  const [saveErrors, setSaveErrors] = useState<Record<number, string>>({})
  const [savedTimes, setSavedTimes] = useState<Record<number, string>>({})
  const [toast, setToast] = useState('')
  const [confirm, setConfirm] = useState(false)
  const [submitState, setSubmitState] = useState<'idle' | 'loading' | 'error'>(
    'idle',
  )
  const [submitError, setSubmitError] = useState('')
  const [lockedMessage, setLockedMessage] = useState('')
  const [timer, setTimer] = useState<{
    submissionId: number
    seconds: number
  } | null>(null)
  const seconds =
    loadedWorkspace && timer?.submissionId === loadedWorkspace.submission_id
      ? timer.seconds
      : (loadedWorkspace?.remaining_seconds ?? 0)
  const saveTimers = useRef(new Map<number, ReturnType<typeof setTimeout>>())
  const draftsRef = useRef(new Map<number, string>())
  const persistedRef = useRef(new Map<number, string>())
  const saveInFlightRef = useRef(new Map<number, Promise<boolean>>())
  const initializedSubmissionRef = useRef<number | null>(null)
  const submitInFlightRef = useRef(false)
  const timeExpiredRef = useRef(false)
  const activityRecorderRef = useRef<ActivityRecorder | null>(null)
  const specialInputRef = useRef<string | null>(null)

  const flushActivity = useCallback(async () => {
    const recorder = activityRecorderRef.current
    if (!recorder) {
      setActivityError('Pencatat aktivitas belum siap.')
      return false
    }
    try {
      await recorder.flush()
      setActivityError('')
      return true
    } catch (error) {
      setActivityError(errorMessage(error))
      return false
    }
  }, [])

  const recordActivity = useCallback(
    (
      type: ActivityType,
      answerId: number | null = null,
      payload: Record<string, unknown> = {},
    ) => {
      const recorder = activityRecorderRef.current
      if (!recorder) {
        setActivityError('Pencatat aktivitas belum siap.')
        return false
      }
      try {
        recorder.record(type, answerId, payload)
        if (recorder.pendingCount >= 20) void flushActivity()
        return true
      } catch (error) {
        setActivityError(errorMessage(error))
        return false
      }
    },
    [flushActivity],
  )

  useEffect(() => {
    if (!loadedWorkspace) return
    try {
      const recorder = new ActivityRecorder(
        loadedWorkspace.submission_id,
        loadedWorkspace.started_at,
      )
      activityRecorderRef.current = recorder
      // oxlint-disable-next-line react/set-state-in-effect
      setActivityError('')
    } catch (error) {
      activityRecorderRef.current = null
      setActivityError(errorMessage(error))
    }
    return () => {
      if (
        activityRecorderRef.current?.submissionId ===
        loadedWorkspace.submission_id
      ) {
        activityRecorderRef.current = null
      }
    }
  }, [loadedWorkspace, flushActivity])

  useEffect(() => {
    if (!loadedWorkspace) return
    const timer = window.setInterval(() => void flushActivity(), 3000)
    return () => window.clearInterval(timer)
  }, [loadedWorkspace, flushActivity])

  useEffect(() => {
    if (!loadedWorkspace) return
    const onVisibilityChange = () => {
      if (document.hidden) {
        setLeaves((value) => value + 1)
        setToast('Kamu meninggalkan halaman tugas. Aktivitas ini dicatat.')
        recordActivity('tab_hidden')
        void flushActivity()
      } else {
        recordActivity('tab_visible')
      }
    }
    document.addEventListener('visibilitychange', onVisibilityChange)
    return () =>
      document.removeEventListener('visibilitychange', onVisibilityChange)
  }, [loadedWorkspace, recordActivity, flushActivity])

  useEffect(() => {
    if (!loadedWorkspace) return
    // Keep the displayed countdown aligned with each fresh server response.
    // oxlint-disable-next-line react/set-state-in-effect
    setTimer({
      submissionId: loadedWorkspace.submission_id,
      seconds: loadedWorkspace.remaining_seconds,
    })
    timeExpiredRef.current = loadedWorkspace.remaining_seconds === 0
    if (initializedSubmissionRef.current !== loadedWorkspace.submission_id) {
      initializedSubmissionRef.current = loadedWorkspace.submission_id
      const answers = loadedWorkspace.questions.map(
        (question) => question.content ?? '',
      )
      draftsRef.current.clear()
      persistedRef.current.clear()
      loadedWorkspace.questions.forEach((question, index) => {
        if (question.answer_id > 0) {
          draftsRef.current.set(question.answer_id, answers[index])
          persistedRef.current.set(question.answer_id, answers[index])
        }
      })
      setEditedAnswers({
        submissionId: loadedWorkspace.submission_id,
        values: answers,
      })
      setActive(0)
      setSaveStatuses({})
      setSaveErrors({})
      setSavedTimes({})
      setLockedMessage('')
    }
  }, [loadedWorkspace])

  useEffect(() => {
    if (!loadedWorkspace) return
    const timer = window.setInterval(
      () =>
        setTimer((current) => {
          const currentSeconds =
            current?.submissionId === loadedWorkspace.submission_id
              ? current.seconds
              : loadedWorkspace.remaining_seconds
          return {
            submissionId: loadedWorkspace.submission_id,
            seconds: Math.max(0, currentSeconds - 1),
          }
        }),
      1000,
    )
    return () => window.clearInterval(timer)
  }, [loadedWorkspace])

  useEffect(() => {
    let refreshedAt = 0
    const refreshWorkspace = () => {
      if (document.visibilityState !== 'visible') return
      const now = Date.now()
      if (now - refreshedAt < 1000) return
      refreshedAt = now
      retryWorkspaceRef.current()
    }
    document.addEventListener('visibilitychange', refreshWorkspace)
    window.addEventListener('focus', refreshWorkspace)
    return () => {
      document.removeEventListener('visibilitychange', refreshWorkspace)
      window.removeEventListener('focus', refreshWorkspace)
    }
  }, [])

  useEffect(() => {
    if (!toast) return
    const timer = window.setTimeout(() => setToast(''), 3200)
    return () => window.clearTimeout(timer)
  }, [toast])

  useEffect(
    () => () => {
      saveTimers.current.forEach((timeout) => clearTimeout(timeout))
      saveTimers.current.clear()
    },
    [],
  )

  if (resource.status !== 'ready') {
    return <ResourceState emptyTitle="Workspace kosong" resource={resource} />
  }

  const workspace = resource.data
  const questions = workspace.questions
  if (!questions.length) {
    return (
      <div className="p-6">
        <EmptyState
          description="Pengerjaan ini belum memiliki soal."
          title="Tidak ada soal"
        />
      </div>
    )
  }
  const answerValues = questions.map(
    (question, index) =>
      editedAnswers?.submissionId === workspace.submission_id
        ? (editedAnswers.values[index] ?? question.content ?? '')
        : (question.content ?? ''),
  )
  const current = questions[active]
  const answerId = current.answer_id
  const answered = answerValues.filter((answer) => answer.trim()).length
  const count =
    current.type === 'essay'
      ? `${answerValues[active].trim() ? answerValues[active].trim().split(/\s+/).length : 0} kata`
      : `${answerValues[active].length} karakter`
  const timerText = `${String(Math.floor(seconds / 60)).padStart(2, '0')}:${String(
    seconds % 60,
  ).padStart(2, '0')}`
  const saveState =
    saveStatuses[answerId] === 'saving'
      ? 'Menyimpan...'
      : saveStatuses[answerId] === 'retrying'
        ? 'Gagal menyimpan, mencoba lagi...'
        : saveStatuses[answerId] === 'saved'
          ? `Tersimpan pukul ${savedTimes[answerId] ?? ''}`
          : saveStatuses[answerId] === 'error'
            ? 'Gagal menyimpan'
            : saveStatuses[answerId] === 'blocked'
              ? 'Simpanan terkunci'
              : 'Jawaban dimuat dari server'
  const answerLocked =
    seconds === 0 || workspace.status !== 'in_progress' || Boolean(lockedMessage)

  const setAnswerSaveStatus = (
    id: number,
    status: SaveStatus,
    message = '',
  ) => {
    setSaveStatuses((currentStatuses) => ({ ...currentStatuses, [id]: status }))
    setSaveErrors((currentErrors) => {
      if (!message) {
        const nextErrors = { ...currentErrors }
        delete nextErrors[id]
        return nextErrors
      }
      return { ...currentErrors, [id]: message }
    })
  }

  const saveAnswer = (id: number, content: string): Promise<boolean> => {
    const inFlight = saveInFlightRef.current.get(id)
    if (inFlight) return inFlight

    const operation = (async () => {
      let nextContent = content
      let retries = 0
      while (true) {
        if (id < 1) {
          setLockedMessage(
            'ID jawaban tidak tersedia dari server; jawaban tidak dapat disimpan.',
          )
          setAnswerSaveStatus(
            id,
            'blocked',
            'ID jawaban tidak tersedia dari server.',
          )
          return false
        }
        setAnswerSaveStatus(id, 'saving')
        try {
          const result = await api.put<StudentSaveAnswerResponse>(
            endpoints.student.answer(id),
            { content: nextContent },
          )
          const formattedSavedTime = savedTime(result.saved_at)
          if (!formattedSavedTime) {
            throw new ApiError(
              'Respons server berisi waktu penyimpanan yang tidak valid.',
              502,
              'INVALID_RESPONSE',
            )
          }
          persistedRef.current.set(id, nextContent)
          const latestContent = draftsRef.current.get(id)
          if (latestContent !== undefined && latestContent !== nextContent) {
            nextContent = latestContent
            retries = 0
            continue
          }
          setSavedTimes((currentTimes) => ({
            ...currentTimes,
            [id]: formattedSavedTime,
          }))
          setAnswerSaveStatus(id, 'saved')
          return true
        } catch (error) {
          const latestContent = draftsRef.current.get(id)
          if (latestContent !== undefined && latestContent !== nextContent) {
            nextContent = latestContent
            retries = 0
            continue
          }
          const code = error instanceof ApiError ? error.code : ''
          if (code === 'TIME_EXPIRED') {
            timeExpiredRef.current = true
            setTimer({ submissionId: workspace.submission_id, seconds: 0 })
          }
          if (code === 'SUBMISSION_LOCKED' || code === 'ALREADY_SUBMITTED') {
            setLockedMessage(saveErrorMessage(error))
          }
          if (
            code === 'TIME_EXPIRED' ||
            code === 'SUBMISSION_LOCKED' ||
            code === 'ALREADY_SUBMITTED'
          ) {
            setAnswerSaveStatus(id, 'blocked', saveErrorMessage(error))
            return false
          }
          if (retries < 3) {
            retries += 1
            setAnswerSaveStatus(id, 'retrying', saveErrorMessage(error))
            await new Promise((resolve) => window.setTimeout(resolve, 800))
            continue
          }
          setAnswerSaveStatus(id, 'error', saveErrorMessage(error))
          return false
        }
      }
    })()

    saveInFlightRef.current.set(id, operation)
    void operation.then(
      () => saveInFlightRef.current.delete(id),
      () => saveInFlightRef.current.delete(id),
    )
    return operation
  }

  const scheduleSave = (id: number, content: string) => {
    const timerId = saveTimers.current.get(id)
    if (timerId) clearTimeout(timerId)
    saveTimers.current.set(
      id,
      window.setTimeout(() => {
        saveTimers.current.delete(id)
        void saveAnswer(id, content)
      }, 800),
    )
  }

  const updateAnswer = (value: string) => {
    setEditedAnswers({
      submissionId: workspace.submission_id,
      values: answerValues.map((answer, index) =>
        index === active ? value : answer,
      ),
    })
    draftsRef.current.set(answerId, value)
    setAnswerSaveStatus(answerId, 'saving')
    scheduleSave(answerId, value)
  }

  const handleAnswerChange = (value: string) => {
    if (specialInputRef.current === value) {
      specialInputRef.current = null
    } else {
      specialInputRef.current = null
      for (const change of textChanges(answerValues[active], value)) {
        if (change.type === 'type') {
          recordTextActivity(
            'type',
            answerId,
            change.payload.position,
            change.payload.text,
          )
        } else {
          recordActivity(change.type, answerId, change.payload)
        }
      }
    }
    updateAnswer(value)
  }

  const recordTextActivity = (
    type: 'type' | 'paste' | 'drop',
    eventAnswerId: number,
    position: number,
    text: string,
  ) => {
    const chunks = textChunks(text)
    if (chunks.length === 0) {
      return recordActivity(type, eventAnswerId, {
        position,
        text,
        length: text.length,
      })
    }
    let recorded = true
    for (const chunk of chunks) {
      if (
        !recordActivity(type, eventAnswerId, {
          position: position + chunk.offset,
          text: chunk.text,
          length: chunk.text.length,
        })
      ) {
        recorded = false
      }
    }
    return recorded
  }

  const recordTextTransfer = (
    type: 'paste' | 'drop',
    text: string,
    from: number,
    to: number,
  ) => {
    const currentValue = answerValues[active]
    const position = Math.max(0, Math.min(from, currentValue.length))
    const end = Math.max(position, Math.min(to, currentValue.length))
    specialInputRef.current =
      currentValue.slice(0, position) + text + currentValue.slice(end)
    const recorded = recordTextActivity(type, answerId, position, text)
    if (type === 'paste' && recorded) {
      setPastes((value) => value + 1)
      setToast('Teks tempelan terdeteksi dan dicatat.')
    }
  }

  const switchQuestion = (nextIndex: number) => {
    if (nextIndex === active || !questions[nextIndex]) return
    recordActivity('question_switch', null, {
      from_question_id: current.question_id,
      to_question_id: questions[nextIndex].question_id,
    })
    specialInputRef.current = null
    setActive(nextIndex)
  }

  const retrySave = () => {
    const currentDraft = draftsRef.current.get(answerId) ?? answerValues[active]
    void saveAnswer(answerId, currentDraft)
  }

  const submit = async () => {
    if (submitInFlightRef.current) return
    submitInFlightRef.current = true
    setSubmitError('')
    setSubmitState('loading')

    try {
      const saveIds = new Set([
        ...[...draftsRef.current].filter(([id, value]) => persistedRef.current.get(id) !== value).map(([id]) => id),
        ...saveInFlightRef.current.keys(),
      ])
      const pendingSaves = [...saveIds].map((id) => {
        const timerId = saveTimers.current.get(id)
        if (timerId) {
          clearTimeout(timerId)
          saveTimers.current.delete(id)
        }
        return saveAnswer(id, draftsRef.current.get(id) ?? '')
      })
      const savesComplete = (await Promise.all(pendingSaves)).every(Boolean)
      if (!savesComplete && !timeExpiredRef.current && seconds > 0) {
        setSubmitState('error')
        setSubmitError('Jawaban belum tersimpan. Periksa status simpan lalu coba lagi.')
        return
      }

      const submitEventRecorded = recordActivity('submit')
      if (!submitEventRecorded || !(await flushActivity())) {
        setSubmitState('error')
        setSubmitError(
          'Catatan aktivitas belum terkirim. Periksa koneksi lalu coba kumpulkan lagi.',
        )
        return
      }

      const submitted = await api.post<StudentSubmissionSubmitResponse>(
        endpoints.student.submissionSubmit(workspace.submission_id),
      )
      if (
        submitted.submission_id !== workspace.submission_id ||
        (submitted.status !== 'submitted' && submitted.status !== 'graded')
      ) {
        throw new ApiError(
          'Server belum mengonfirmasi perubahan status pengumpulan.',
          502,
          'INVALID_SUBMISSION_RESPONSE',
        )
      }
      go(paths.student.success(workspace.assignment_id))
    } catch (error) {
      if (
        error instanceof ApiError &&
        (error.code === 'ALREADY_SUBMITTED' || error.code === 'SUBMISSION_LOCKED')
      ) {
        go(paths.student.submitted(workspace.assignment_id))
        return
      }
      if (error instanceof ApiError && error.code === 'TIME_EXPIRED') {
        timeExpiredRef.current = true
        setTimer({ submissionId: workspace.submission_id, seconds: 0 })
      }
      setSubmitState('error')
      setSubmitError(submitErrorMessage(error))
    } finally {
      submitInFlightRef.current = false
    }
  }

  return (
    <div className="h-screen overflow-hidden bg-[#f2f5f3] max-[760px]:h-auto max-[760px]:min-h-screen max-[760px]:overflow-visible">
      <header className="flex h-[68px] items-center gap-[13px] border-b border-line bg-surface px-[21px] max-[760px]:sticky max-[760px]:top-0 max-[760px]:z-[8]">
        <button
          className="flex h-[37px] w-[37px] items-center justify-center rounded-lg border border-line bg-surface"
          onClick={() => go(paths.student.assignment(workspace.assignment_id))}
          type="button"
        >
          <Icon name="back" />
        </button>
        <div className="min-w-0 flex-1">
          <b className="block truncate text-[12px] max-[760px]:max-w-[130px]">
            {workspace.title}
          </b>
          <span className="mt-[3px] flex items-center gap-[5px] text-[8px] text-muted">
            <i
              className={cn(
                'h-[6px] w-[6px] rounded-full',
                saveStatuses[answerId] === 'saving' ||
                  saveStatuses[answerId] === 'retrying'
                  ? 'animate-pulse bg-amber'
                  : saveStatuses[answerId] === 'error' ||
                      saveStatuses[answerId] === 'blocked'
                    ? 'bg-danger'
                    : 'bg-brand',
              )}
            />
            {saveState}
            {(saveStatuses[answerId] === 'error' ||
              saveStatuses[answerId] === 'blocked') && (
              <span className="text-danger">{saveErrors[answerId]}</span>
            )}
            {saveStatuses[answerId] === 'error' && (
              <>
                <button
                  className="border-0 bg-transparent p-0 font-bold text-brand underline"
                  onClick={retrySave}
                  type="button"
                >
                  Coba lagi
                </button>
              </>
            )}
          </span>
        </div>
        <div className="mr-[3px] border-r border-line pr-[18px] text-right max-[760px]:pr-[9px]">
          <span className="block text-[7px] font-bold tracking-[0.08em] text-muted max-[760px]:hidden">
            SISA WAKTU
          </span>
          <b className="block font-heading text-[17px] tracking-[0.02em] max-[760px]:text-[13px]">
            {timerText}
          </b>
        </div>
        <Button
          className="max-[760px]:px-[11px] max-[760px]:text-[10px]"
          onClick={() =>
            workspace.status === 'in_progress'
              ? setConfirm(true)
              : go(paths.student.submitted(workspace.assignment_id))
          }
        >
          {workspace.status === 'in_progress' ? 'Kumpulkan' : 'Lihat pengumpulan'}
        </Button>
      </header>

      <div className="grid h-[calc(100vh-68px)] grid-cols-[225px_1fr] max-[760px]:block max-[760px]:h-auto">
        <aside className="flex flex-col border-r border-line bg-surface px-[14px] py-[22px] max-[760px]:sticky max-[760px]:top-[68px] max-[760px]:z-[6] max-[760px]:overflow-x-auto max-[760px]:border-b max-[760px]:border-r-0 max-[760px]:p-[11px]">
          <div className="px-2 max-[760px]:hidden">
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              DAFTAR SOAL
            </span>
            <h2 className="mb-[18px] mt-0 font-heading text-[13px]">
              {answered} dari {questions.length} terisi
            </h2>
          </div>
          <nav className="flex flex-col gap-[5px] max-[760px]:flex-row">
            {questions.map((question, index) => (
              <button
                className={cn(
                  'grid grid-cols-[auto_1fr_auto] items-center gap-2 rounded-lg border border-transparent p-[10px] text-left',
                  active === index && 'border-[#cfe1d8] bg-brand-soft',
                  'max-[760px]:min-w-[58px] max-[760px]:p-[7px]',
                )}
                key={question.question_id}
                onClick={() => switchQuestion(index)}
                type="button"
              >
                <span
                  className={cn(
                    'flex h-[29px] w-[29px] items-center justify-center rounded-[6px] bg-[#f0f3f1] font-heading text-[10px] font-extrabold max-[760px]:h-[32px] max-[760px]:w-[32px]',
                    active === index && 'bg-brand text-white',
                  )}
                >
                  {index + 1}
                </span>
                <div className="max-[760px]:hidden">
                  <b className="block text-[9px]">Soal {index + 1}</b>
                  <small className="mt-[2px] block text-[8px] text-muted">
                    {questionType(question.type)}
                  </small>
                </div>
                <i
                  className={cn(
                    'h-[8px] w-[8px] rounded-full border border-[#b9c3be] max-[760px]:hidden',
                    answerValues[index].trim() && 'border-brand bg-brand',
                  )}
                />
                <em className="hidden text-[7px] not-italic text-muted max-[760px]:block">
                  {answerValues[index].trim() ? 'Terisi' : 'Kosong'}
                </em>
              </button>
            ))}
          </nav>
          <div className="mt-auto flex gap-[14px] border-t border-line px-[7px] pt-[15px] max-[760px]:hidden">
            <span className="flex items-center gap-[5px] text-[8px] text-muted">
              <i className="h-[8px] w-[8px] rounded-full border border-brand bg-brand" />{' '}
              Terisi
            </span>
            <span className="flex items-center gap-[5px] text-[8px] text-muted">
              <i className="h-[8px] w-[8px] rounded-full border border-[#b9c3be]" />{' '}
              Kosong
            </span>
          </div>
        </aside>

        <main className="overflow-auto">
          {seconds === 0 && (
            <div className="sticky top-0 z-[4] flex items-center gap-2 border-b border-[#ead4a8] bg-amber-soft px-[25px] py-[11px] text-[10px] text-amber max-[760px]:top-[68px]">
              <Icon name="info" size={18} />
              Waktu pengerjaan habis. Jawabanmu yang tersimpan tidak bisa diubah
              lagi. Silakan kumpulkan.
            </div>
          )}
          {lockedMessage && (
            <div className="sticky top-0 z-[4] flex items-center gap-2 border-b border-[#ead4a8] bg-amber-soft px-[25px] py-[11px] text-[10px] text-amber max-[760px]:top-[68px]">
              <Icon name="info" size={18} />
              {lockedMessage}
            </div>
          )}
          <div className="sticky top-0 z-[3] flex min-h-[41px] items-center gap-2 border-b border-[#d5e2db] bg-[#edf4f0] px-[25px] py-[7px] text-brand max-[760px]:static max-[760px]:flex-wrap max-[760px]:items-start max-[760px]:px-[14px] max-[760px]:py-[9px]">
            <Icon name="eye" size={17} />
            <span className="mr-auto text-[9px] max-[760px]:min-w-[calc(100%-30px)] max-[760px]:flex-1">
              Aktivitas mengetik dan berpindah tab dicatat untuk ditinjau guru.
            </span>
            <Badge tone="purple">Ditempel: {pastes} kali</Badge>
            <Badge tone="amber">Keluar tab: {leaves} kali</Badge>
          </div>
          {activityError && (
            <div
              className="flex items-center justify-between gap-3 border-b border-[#ecd3d8] bg-[#fbf0f1] px-[25px] py-[9px] text-[10px] text-[#8b4f5c] max-[760px]:px-[14px]"
              role="alert"
            >
              <span>Catatan aktivitas belum terkirim: {activityError}</span>
              <button
                className="shrink-0 border-0 bg-transparent p-0 font-bold text-brand underline"
                onClick={() => void flushActivity()}
                type="button"
              >
                Coba lagi
              </button>
            </div>
          )}

          <article className="mx-auto max-w-[900px] px-[clamp(22px,5vw,65px)] pb-[70px] pt-[38px] max-[760px]:p-[26px_15px_55px]">
            <div className="flex items-center gap-2">
              <span className="font-heading text-[9px] font-extrabold tracking-[0.12em] text-brand">
                SOAL {active + 1} DARI {questions.length}
              </span>
              <Badge
                tone={current.type === 'code' ? 'purple' : current.type === 'query' ? 'amber' : 'blue'}
              >
                {questionType(current.type)}
              </Badge>
              <b className="ml-auto text-[9px] text-muted">{current.weight} poin</b>
            </div>
            <h1 className="my-4 mb-[30px] font-heading text-[clamp(21px,2.5vw,28px)] leading-[1.4] tracking-[-0.035em] max-[760px]:mb-[22px] max-[760px]:text-[20px]">
              {current.prompt}
            </h1>

            <div className="mb-[7px] flex items-center justify-between">
              <label className="text-[10px] font-bold" htmlFor="answer">
                Jawaban kamu
              </label>
              <span className="text-[9px] text-muted">{count}</span>
            </div>

            {current.type === 'essay' && (
              <textarea
                className="min-h-[340px] w-full resize-y rounded-[10px] border border-line bg-surface p-[17px] outline-none focus:border-brand focus:shadow-[0_0_0_3px_rgba(23,107,74,0.08)] read-only:cursor-not-allowed read-only:bg-[#f2f4f3] read-only:text-muted max-[760px]:min-h-[330px]"
                id="answer"
                onBlur={() => recordActivity('blur', answerId)}
                onChange={(event) => handleAnswerChange(event.target.value)}
                onDrop={(event) =>
                  recordTextTransfer(
                    'drop',
                    event.dataTransfer.getData('text/plain'),
                    event.currentTarget.selectionStart ?? 0,
                    event.currentTarget.selectionEnd ?? 0,
                  )
                }
                onFocus={() => recordActivity('focus', answerId)}
                onPaste={(event) =>
                  recordTextTransfer(
                    'paste',
                    event.clipboardData.getData('text/plain'),
                    event.currentTarget.selectionStart ?? 0,
                    event.currentTarget.selectionEnd ?? 0,
                  )
                }
                placeholder="Tulis jawabanmu di sini..."
                readOnly={answerLocked}
                value={answerValues[active]}
              />
            )}

            {(current.type === 'code' || current.type === 'query') && (
              <div className="overflow-hidden rounded-[10px] bg-[#17231e] text-[#d8e8e1]">
                <div className="flex items-center justify-between border-b border-[#2c3c35] bg-[#101a16] px-[15px] py-[11px]">
                  <span className="font-heading text-[10px] font-bold text-[#9ed3bc]">
                    {current.language || 'Teks'}
                  </span>
                  <small className="text-[8px] text-[#71847b]">
                    Editor jawaban
                  </small>
                </div>
                <Suspense
                  fallback={
                    <div className="min-h-[340px] p-[15px] font-mono text-[11px] text-[#9aada4]">
                      Memuat editor...
                    </div>
                  }
                >
                  <CodeAnswerEditor
                    language={
                      current.type === 'query' ||
                      current.language?.toLowerCase().includes('sql')
                        ? 'sql'
                        : 'python'
                    }
                    onBlur={() => recordActivity('blur', answerId)}
                    onChange={handleAnswerChange}
                    onDropText={(text, from, to) =>
                      recordTextTransfer('drop', text, from, to)
                    }
                    onFocus={() => recordActivity('focus', answerId)}
                    onPasteText={(text, from, to) =>
                      recordTextTransfer('paste', text, from, to)
                    }
                    readOnly={answerLocked}
                    value={answerValues[active]}
                  />
                </Suspense>
              </div>
            )}

            {current.type === 'short' && (
              <input
                className="w-full rounded-[10px] border border-line bg-surface p-[17px] text-[15px] outline-none focus:border-brand focus:shadow-[0_0_0_3px_rgba(23,107,74,0.08)] read-only:cursor-not-allowed read-only:bg-[#f2f4f3] read-only:text-muted"
                id="answer"
                onBlur={() => recordActivity('blur', answerId)}
                onChange={(event) => handleAnswerChange(event.target.value)}
                onDrop={(event) =>
                  recordTextTransfer(
                    'drop',
                    event.dataTransfer.getData('text/plain'),
                    event.currentTarget.selectionStart ?? 0,
                    event.currentTarget.selectionEnd ?? 0,
                  )
                }
                onFocus={() => recordActivity('focus', answerId)}
                onPaste={(event) =>
                  recordTextTransfer(
                    'paste',
                    event.clipboardData.getData('text/plain'),
                    event.currentTarget.selectionStart ?? 0,
                    event.currentTarget.selectionEnd ?? 0,
                  )
                }
                placeholder="Ketik jawaban singkat..."
                readOnly={answerLocked}
                value={answerValues[active]}
              />
            )}

            <div className="mt-[18px] flex justify-between">
              <Button
                disabled={active === 0}
                onClick={() => switchQuestion(active - 1)}
                variant="secondary"
              >
                <Icon name="back" size={16} /> Sebelumnya
              </Button>
              {active < questions.length - 1 && (
                <Button
                  className="ml-auto"
                  onClick={() => switchQuestion(active + 1)}
                >
                  Soal berikutnya <Icon name="arrow" size={16} />
                </Button>
              )}
            </div>
          </article>
        </main>
      </div>

      {toast && (
        <div className="fixed bottom-[22px] left-1/2 z-[100] flex w-max max-w-[calc(100%-28px)] -translate-x-1/2 items-center gap-[9px] rounded-[9px] bg-dark px-[17px] py-[13px] text-[10px] text-white shadow-panel max-[760px]:bottom-[15px]">
          <Icon name="info" size={18} />
          {toast}
        </div>
      )}

      {confirm && (
        <Modal onClose={() => setConfirm(false)}>
          <div className="mb-4 flex h-[42px] w-[42px] items-center justify-center rounded-[9px] bg-brand-soft text-brand">
            <Icon name="task" />
          </div>
          <h2 className="mb-[6px] mt-0 font-heading text-[22px]">
            Kumpulkan tugas?
          </h2>
          <p className="text-[11px] text-muted">
            Periksa ringkasan jawabanmu sebelum melanjutkan.
          </p>
          <div className="my-5 mb-3 grid grid-cols-2 rounded-[9px] bg-[#f4f7f5]">
            <div className="border-r border-line p-[14px] text-center">
              <strong className="block font-heading text-[22px]">{answered}</strong>
              <span className="block text-[8px] text-muted">Soal terjawab</span>
            </div>
            <div className="p-[14px] text-center">
              <strong className="block font-heading text-[22px]">
                {questions.length - answered}
              </strong>
              <span className="block text-[8px] text-muted">Belum terjawab</span>
            </div>
          </div>
          {answered < questions.length && (
            <div className="flex items-center gap-[7px] rounded-[7px] bg-amber-soft p-[10px] text-[9px] text-amber">
              <Icon name="info" size={18} />
              Masih ada {questions.length - answered} soal yang belum dijawab.
            </div>
          )}
          {seconds === 0 && (
            <div className="mt-[10px] flex items-center gap-[7px] rounded-[7px] bg-amber-soft p-[10px] text-[9px] text-amber">
              <Icon name="info" size={18} />
              Hanya jawaban yang sudah tersimpan di server yang akan dikumpulkan.
            </div>
          )}
          {submitState === 'error' && (
            <div className="mt-[10px] flex items-center gap-[7px] rounded-[7px] border border-[#ecd3d8] bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]">
              {submitError || 'Tugas belum berhasil dikumpulkan. Coba lagi.'}
            </div>
          )}
          <p className="mt-[17px] border-t border-line pt-[15px] leading-[1.5]">
            <b className="block text-[10px] text-ink">
              Setelah dikumpulkan jawaban tidak bisa diubah.
            </b>
            Pastikan seluruh jawaban sudah sesuai.
          </p>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setConfirm(false)}>
              Periksa lagi
            </Button>
            <Button
              disabled={submitState === 'loading'}
              onClick={() => void submit()}
            >
              {submitState === 'loading'
                ? 'Mengumpulkan...'
                : submitState === 'error'
                  ? 'Coba lagi'
                  : 'Ya, kumpulkan'}
            </Button>
          </div>
        </Modal>
      )}
    </div>
  )
}
