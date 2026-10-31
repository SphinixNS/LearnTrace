import { useEffect, useRef, useState } from 'react'
import { useParams } from 'react-router-dom'
import { parseRecordId, paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Modal } from '../../components/app/Modal'
import { cn } from '../../lib/cn'
import { endpoints } from '../../lib/endpoints'
import type { StudentWorkspace } from '../../lib/types'
import { useResource } from '../../lib/useResource'
import { EmptyState, ResourceState } from '../../components/app/states'

function questionType(type: StudentWorkspace['questions'][number]['type']) {
  if (type === 'code') return 'Kode'
  if (type === 'query') return 'Query'
  if (type === 'short') return 'Jawaban Singkat'
  return 'Essay'
}

export function WorkspacePage() {
  const { submissionId } = useParams()
  const id = parseRecordId(submissionId)
  const go = useGo()
  const resource = useResource<StudentWorkspace>(
    id ? endpoints.student.submissionWorkspace(id) : null,
  )
  const loadedWorkspace = resource.status === 'ready' ? resource.data : null
  const [editedAnswers, setEditedAnswers] = useState<{
    submissionId: number
    values: string[]
  } | null>(null)
  const [active, setActive] = useState(0)
  const [pastes, setPastes] = useState(0)
  const [leaves, setLeaves] = useState(0)
  const [saveState, setSaveState] = useState('Jawaban dimuat dari server')
  const [toast, setToast] = useState('')
  const [confirm, setConfirm] = useState(false)
  const [submitState, setSubmitState] = useState<'idle' | 'loading' | 'error'>(
    'idle',
  )
  const [timer, setTimer] = useState<{
    submissionId: number
    seconds: number
  } | null>(null)
  const seconds =
    loadedWorkspace && timer?.submissionId === loadedWorkspace.submission_id
      ? timer.seconds
      : (loadedWorkspace?.remaining_seconds ?? 0)
  const saveTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const saveAttempts = useRef(0)
  const hiddenAt = useRef(false)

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
    const timeout = () => {
      if (loadedWorkspace) {
        setTimer({
          submissionId: loadedWorkspace.submission_id,
          seconds: 0,
        })
      }
    }
    const submitError = () => {
      setConfirm(true)
      setSubmitState('error')
    }
    window.addEventListener('demo-timeout', timeout)
    window.addEventListener('demo-submit-error', submitError)
    return () => {
      window.removeEventListener('demo-timeout', timeout)
      window.removeEventListener('demo-submit-error', submitError)
    }
  }, [loadedWorkspace])

  useEffect(() => {
    const registerLeave = () => {
      if (hiddenAt.current) return
      hiddenAt.current = true
      setLeaves((value) => value + 1)
    }
    const registerReturn = () => {
      if (!hiddenAt.current) return
      hiddenAt.current = false
      setToast('Kamu meninggalkan halaman tugas. Aktivitas ini dicatat.')
    }
    const onVisibility = () =>
      document.hidden ? registerLeave() : registerReturn()
    const onBlur = () => registerLeave()
    const onFocus = () => registerReturn()
    document.addEventListener('visibilitychange', onVisibility)
    window.addEventListener('blur', onBlur)
    window.addEventListener('focus', onFocus)
    return () => {
      document.removeEventListener('visibilitychange', onVisibility)
      window.removeEventListener('blur', onBlur)
      window.removeEventListener('focus', onFocus)
    }
  }, [])

  useEffect(() => {
    if (!toast) return
    const timer = window.setTimeout(() => setToast(''), 3200)
    return () => window.clearTimeout(timer)
  }, [toast])

  const onPaste = () => {
    setPastes((value) => value + 1)
    setToast('Teks tempelan terdeteksi dan dicatat.')
  }

  if (resource.status !== 'ready') {
    return <ResourceState emptyTitle="Workspace kosong" resource={resource} />
  }

  const workspace = resource.data
  const updateAnswer = (value: string) => {
    setEditedAnswers({
      submissionId: workspace.submission_id,
      values: answerValues.map((answer, index) =>
        index === active ? value : answer,
      ),
    })
    saveAttempts.current += 1
    setSaveState('Menyimpan...')
    if (saveTimer.current) clearTimeout(saveTimer.current)
    if (saveAttempts.current % 6 === 0) {
      saveTimer.current = setTimeout(() => {
        setSaveState('Gagal menyimpan, mencoba lagi...')
        saveTimer.current = setTimeout(() => {
          setSaveState('Menyimpan...')
          saveTimer.current = setTimeout(() => {
            setSaveState(
              `Tersimpan otomatis ${new Date().toLocaleTimeString('id-ID', {
                hour12: false,
              })}`,
            )
          }, 700)
        }, 1000)
      }, 650)
      return
    }
    saveTimer.current = setTimeout(() => {
      setSaveState(
        `Tersimpan otomatis ${new Date().toLocaleTimeString('id-ID', {
          hour12: false,
        })}`,
      )
    }, 800)
  }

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
  const answered = answerValues.filter((answer) => answer.trim()).length
  const count =
    current.type === 'essay'
      ? `${answerValues[active].trim() ? answerValues[active].trim().split(/\s+/).length : 0} kata`
      : `${answerValues[active].length} karakter`
  const timerText = `${String(Math.floor(seconds / 60)).padStart(2, '0')}:${String(
    seconds % 60,
  ).padStart(2, '0')}`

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
                saveState === 'Menyimpan...'
                  ? 'animate-pulse bg-amber'
                  : 'bg-brand',
              )}
            />
            {saveState}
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
          onClick={() => setConfirm(true)}
        >
          Kumpulkan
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
                onClick={() => setActive(index)}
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
          <div className="sticky top-0 z-[3] flex min-h-[41px] items-center gap-2 border-b border-[#d5e2db] bg-[#edf4f0] px-[25px] py-[7px] text-brand max-[760px]:static max-[760px]:flex-wrap max-[760px]:items-start max-[760px]:px-[14px] max-[760px]:py-[9px]">
            <Icon name="eye" size={17} />
            <span className="mr-auto text-[9px] max-[760px]:min-w-[calc(100%-30px)] max-[760px]:flex-1">
              Aktivitas mengetik dan berpindah tab dicatat untuk ditinjau guru.
            </span>
            <Badge tone="purple">Ditempel: {pastes} kali</Badge>
            <Badge tone="amber">Keluar tab: {leaves} kali</Badge>
          </div>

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
                onChange={(event) => updateAnswer(event.target.value)}
                onPaste={onPaste}
                placeholder="Tulis jawabanmu di sini..."
                readOnly={seconds === 0}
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
                <div className="grid min-h-[340px] grid-cols-[42px_1fr]">
                  <div className="flex flex-col border-r border-[#2c3c35] px-[11px] py-[15px] text-right font-mono text-[11px] leading-[1.75] text-[#63746c]">
                    {Array.from(
                      { length: Math.max(8, answerValues[active].split('\n').length) },
                      (_, index) => (
                        <span key={index}>{index + 1}</span>
                      ),
                    )}
                  </div>
                  <textarea
                    className="min-h-[340px] w-full resize-none border-0 bg-transparent p-[15px] font-mono text-[13px] leading-[1.48] text-[#d8e8e1] outline-none read-only:cursor-not-allowed"
                    id="answer"
                    onChange={(event) => updateAnswer(event.target.value)}
                    onPaste={onPaste}
                    readOnly={seconds === 0}
                    spellCheck={false}
                    value={answerValues[active]}
                  />
                </div>
              </div>
            )}

            {current.type === 'short' && (
              <input
                className="w-full rounded-[10px] border border-line bg-surface p-[17px] text-[15px] outline-none focus:border-brand focus:shadow-[0_0_0_3px_rgba(23,107,74,0.08)] read-only:cursor-not-allowed read-only:bg-[#f2f4f3] read-only:text-muted"
                id="answer"
                onChange={(event) => updateAnswer(event.target.value)}
                onPaste={onPaste}
                placeholder="Ketik jawaban singkat..."
                readOnly={seconds === 0}
                value={answerValues[active]}
              />
            )}

            <div className="mt-[18px] flex justify-between">
              <Button
                disabled={active === 0}
                onClick={() => setActive((value) => value - 1)}
                variant="secondary"
              >
                <Icon name="back" size={16} /> Sebelumnya
              </Button>
              {active < questions.length - 1 && (
                <Button
                  className="ml-auto"
                  onClick={() => setActive((value) => value + 1)}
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
          {submitState === 'error' && (
            <div className="mt-[10px] flex items-center gap-[7px] rounded-[7px] border border-[#ecd3d8] bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]">
              Tugas belum berhasil dikumpulkan. Jawabanmu tetap tersimpan. Coba
              lagi.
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
              onClick={() => {
                setSubmitState('loading')
                window.setTimeout(() => go(paths.student.success), 800)
              }}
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
