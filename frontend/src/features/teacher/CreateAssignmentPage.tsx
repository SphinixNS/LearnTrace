import { useState, type FormEvent } from 'react'
import { useParams } from 'react-router-dom'
import { parseRecordId, paths } from '../../app/paths'
import type { QuestionKind } from '../../app/types'
import { useGo } from '../../app/useGo'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { BackLink } from '../../components/app/links'
import { Page, PageHeader } from '../../components/app/Page'
import { ResourceState } from '../../components/app/states'
import { ApiError, api, errorMessage } from '../../lib/api'
import { endpoints } from '../../lib/endpoints'
import type {
  QuestionType,
  TeacherAssignmentDetail,
  TeacherClassListItem,
  TeacherClassListResponse,
} from '../../lib/types'
import { useResource } from '../../lib/useResource'

type AssignmentDefaults = {
  paste_high: number
  paste_medium: number
  time_limit_minutes: number | null
}

type BuilderQuestion = {
  id: number
  kind: QuestionKind
  prompt: string
  weight: string
  language: string
  key: string
  alternatives: string
}

type FormSection = 'details' | 'questions' | 'thresholds'

type FormErrors = {
  details: string[]
  thresholds: string[]
  questions: Record<number, string[]>
}

type AssignmentInput = {
  class_id: number
  title: string
  instructions: string | null
  due_at: string
  time_limit_minutes: number | null
  paste_high: number
  paste_medium: number
  questions: Array<{
    order_no: number
    type: QuestionType
    prompt: string
    language: string | null
    weight: number
    answer_key: string | null
    alt_keywords: string[]
  }>
}

const emptyErrors = (): FormErrors => ({
  details: [],
  thresholds: [],
  questions: {},
})

function blankQuestion(): BuilderQuestion {
  return {
    id: 1,
    kind: 'Essay',
    prompt: '',
    weight: '100',
    language: '',
    key: '',
    alternatives: '',
  }
}

function editorQuestions(
  assignment: TeacherAssignmentDetail | undefined,
): BuilderQuestion[] {
  if (!assignment) return [blankQuestion()]
  return assignment.questions.map((question) => ({
    id: question.id,
    kind:
      question.type === 'code'
        ? 'Kode'
        : question.type === 'query'
          ? 'Query'
          : question.type === 'short'
            ? 'Jawaban Singkat'
            : 'Essay',
    prompt: question.prompt,
    weight: String(question.weight),
    language: question.language ?? '',
    key: question.answer_key ?? '',
    alternatives: (question.alt_keywords ?? []).join('; '),
  }))
}

function localDateTime(value: string | undefined) {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  const pad = (part: number) => String(part).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function questionType(kind: QuestionKind): QuestionType {
  if (kind === 'Kode') return 'code'
  if (kind === 'Query') return 'query'
  if (kind === 'Jawaban Singkat') return 'short'
  return 'essay'
}

function serverErrorSection(error: unknown): FormSection {
  if (!(error instanceof ApiError)) return 'details'
  const message = error.message.toLowerCase()
  if (
    [
      'LANGUAGE_REQUIRED',
      'ANSWER_KEY_REQUIRED',
      'INVALID_WEIGHT',
      'INVALID_QUESTION_TYPE',
      'DUPLICATE_ORDER_NO',
    ].includes(error.code)
  ) {
    return 'questions'
  }
  if (
    message.includes('paste_') ||
    message.includes('ambang tempel')
  ) {
    return 'thresholds'
  }
  if (
    ['question', 'soal', 'language', 'answer_key', 'weight', 'bobot', 'order_no'].some(
      (field) => message.includes(field),
    )
  ) {
    return 'questions'
  }
  return 'details'
}

function serverErrorMessage(error: unknown) {
  if (error instanceof ApiError) {
    switch (error.code) {
      case 'LANGUAGE_REQUIRED':
        return 'Setiap soal Kode atau Query wajib memiliki bahasa.'
      case 'ANSWER_KEY_REQUIRED':
        return 'Setiap soal Jawaban Singkat wajib memiliki kunci jawaban.'
      case 'INVALID_WEIGHT':
        return 'Bobot setiap soal harus lebih besar dari 0.'
      case 'CLASS_NOT_TAUGHT_BY_YOU':
        return 'Kelas yang dipilih bukan kelas yang Anda ajar.'
      case 'ASSIGNMENT_NOT_EDITABLE':
        return 'Tugas ini sudah tidak dapat diubah.'
      default:
        return error.message
    }
  }
  return errorMessage(error)
}

export function CreateAssignmentPage({
  mode = 'create',
}: {
  mode?: 'create' | 'edit'
}) {
  const { assignmentId } = useParams()
  const id = parseRecordId(assignmentId)
  const assignmentResource = useResource<TeacherAssignmentDetail>(
    mode === 'edit' && id ? endpoints.teacher.assignment(id) : null,
  )
  const classesResource = useResource<TeacherClassListResponse>(
    endpoints.teacher.classes,
  )
  const defaultsResource = useResource<AssignmentDefaults>(
    mode === 'create' ? endpoints.teacher.assignmentDefaults : null,
  )

  if (mode === 'edit' && assignmentResource.status !== 'ready') {
    return (
      <ResourceState
        emptyTitle="Detail tugas kosong"
        resource={assignmentResource}
      />
    )
  }
  if (classesResource.status !== 'ready') {
    return (
      <ResourceState
        emptyTitle="Pilihan kelas kosong"
        resource={classesResource}
      />
    )
  }
  if (mode === 'create' && defaultsResource.status !== 'ready') {
    return (
      <ResourceState
        emptyTitle="Pengaturan tugas kosong"
        resource={defaultsResource}
      />
    )
  }

  const assignment =
    assignmentResource.status === 'ready' ? assignmentResource.data : undefined
  const defaults =
    defaultsResource.status === 'ready' ? defaultsResource.data : undefined

  return (
    <AssignmentEditor
      assignment={assignment}
      classes={classesResource.data.items}
      defaults={defaults}
      key={assignment?.id ?? 'new'}
      mode={mode}
    />
  )
}

function AssignmentEditor({
  mode,
  assignment,
  classes,
  defaults,
}: {
  mode: 'create' | 'edit'
  assignment: TeacherAssignmentDetail | undefined
  classes: TeacherClassListItem[]
  defaults: AssignmentDefaults | undefined
}) {
  const go = useGo()
  const [items, setItems] = useState<BuilderQuestion[]>(() =>
    editorQuestions(assignment),
  )
  const [classId, setClassId] = useState(
    assignment ? String(assignment.class_id) : '',
  )
  const [title, setTitle] = useState(assignment?.title ?? '')
  const [instructions, setInstructions] = useState(
    assignment?.instructions ?? '',
  )
  const [dueAt, setDueAt] = useState(localDateTime(assignment?.due_at))
  const initialTimeLimit =
    assignment?.time_limit_minutes ?? defaults?.time_limit_minutes ?? null
  const [timeLimit, setTimeLimit] = useState(
    initialTimeLimit == null ? '' : String(initialTimeLimit),
  )
  const [limited, setLimited] = useState(initialTimeLimit != null)
  const [pasteHigh, setPasteHigh] = useState(
    assignment?.paste_high ?? defaults?.paste_high ?? 70,
  )
  const [pasteMedium, setPasteMedium] = useState(
    assignment?.paste_medium ?? defaults?.paste_medium ?? 30,
  )
  const [errors, setErrors] = useState<FormErrors>(emptyErrors)
  const [serverError, setServerError] = useState<{
    section: FormSection
    message: string
  } | null>(null)
  const [saving, setSaving] = useState(false)
  const locked =
    assignment != null &&
    (assignment.status === 'published' || assignment.status === 'closed')
  const classOptions = Array.from(
    new Map(classes.map((item) => [item.id, item])).values(),
  )

  const updateQuestion = (id: number, patch: Partial<BuilderQuestion>) =>
    setItems((current) =>
      current.map((item) => (item.id === id ? { ...item, ...patch } : item)),
    )

  const addQuestion = () =>
    setItems((current) => [
      ...current,
      {
        id: Date.now() + current.length,
        kind: 'Essay',
        prompt: '',
        weight: '10',
        language: '',
        key: '',
        alternatives: '',
      },
    ])

  const moveQuestion = (index: number, direction: -1 | 1) =>
    setItems((current) => {
      const target = index + direction
      if (target < 0 || target >= current.length) return current
      const next = [...current]
      ;[next[index], next[target]] = [next[target], next[index]]
      return next
    })

  const validate = () => {
    const next = emptyErrors()
    if (!classId || !Number.isSafeInteger(Number(classId)) || Number(classId) < 1) {
      next.details.push('Pilih kelas yang akan menerima tugas ini.')
    }
    if (!title.trim()) next.details.push('Judul tugas wajib diisi.')
    if (title.trim().length > 200) {
      next.details.push('Judul tugas maksimal 200 karakter.')
    }
    if (!dueAt || Number.isNaN(new Date(dueAt).getTime())) {
      next.details.push('Tenggat tugas wajib diisi dengan tanggal yang valid.')
    }
    if (limited && (!Number.isInteger(Number(timeLimit)) || Number(timeLimit) < 1)) {
      next.details.push('Batas waktu harus berupa jumlah menit minimal 1.')
    }
    if (!items.length) next.questions[0] = ['Tambahkan minimal satu soal.']

    items.forEach((question) => {
      const questionErrors: string[] = []
      if (!question.prompt.trim()) questionErrors.push('Pertanyaan wajib diisi.')
      const weight = Number(question.weight)
      if (!question.weight.trim() || !Number.isFinite(weight) || weight <= 0) {
        questionErrors.push('Bobot harus lebih besar dari 0.')
      }
      if (
        (question.kind === 'Kode' || question.kind === 'Query') &&
        !question.language.trim()
      ) {
        questionErrors.push('Pilih bahasa untuk soal Kode atau Query.')
      }
      if (question.kind === 'Jawaban Singkat' && !question.key.trim()) {
        questionErrors.push('Kunci jawaban wajib diisi untuk Jawaban Singkat.')
      }
      if (questionErrors.length) next.questions[question.id] = questionErrors
    })

    if (
      !Number.isFinite(pasteHigh) ||
      !Number.isFinite(pasteMedium) ||
      pasteHigh < 0 ||
      pasteHigh > 100 ||
      pasteMedium < 0 ||
      pasteMedium > 100 ||
      pasteHigh <= pasteMedium
    ) {
      next.thresholds.push(
        'Ambang tempel harus berada pada 0–100 dan level Tinggi harus lebih besar dari Sedang.',
      )
    }
    return next
  }

  const submit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (locked || saving) return

    setServerError(null)
    const nextErrors = validate()
    setErrors(nextErrors)
    if (
      nextErrors.details.length ||
      nextErrors.thresholds.length ||
      Object.keys(nextErrors.questions).length
    ) {
      return
    }

    const dueDate = new Date(dueAt)
    const body: AssignmentInput = {
      class_id: Number(classId),
      title: title.trim(),
      instructions: instructions.trim() || null,
      due_at: dueDate.toISOString(),
      time_limit_minutes: limited ? Number(timeLimit) : null,
      paste_high: pasteHigh,
      paste_medium: pasteMedium,
      questions: items.map((question, index) => ({
        order_no: index + 1,
        type: questionType(question.kind),
        prompt: question.prompt,
        language:
          question.kind === 'Kode' || question.kind === 'Query'
            ? question.language.trim()
            : null,
        weight: Number(question.weight),
        answer_key:
          question.kind === 'Jawaban Singkat'
            ? question.key.trim()
            : null,
        alt_keywords:
          question.kind === 'Jawaban Singkat'
            ? question.alternatives
                .split(';')
                .map((keyword) => keyword.trim())
                .filter(Boolean)
            : [],
      })),
    }

    setSaving(true)
    try {
      const saved = assignment
        ? await api.put<TeacherAssignmentDetail>(
            endpoints.teacher.assignment(assignment.id),
            body,
          )
        : await api.post<TeacherAssignmentDetail>(
            endpoints.teacher.assignments,
            body,
          )
      go(paths.teacher.taskDetail(saved.id))
    } catch (error) {
      setServerError({
        section: serverErrorSection(error),
        message: serverErrorMessage(error),
      })
    } finally {
      setSaving(false)
    }
  }

  const fieldClass =
    'mt-[6px] block w-full rounded-lg border border-line bg-surface p-[10px] disabled:bg-[#f2f4f3] disabled:text-muted'
  const sectionAlert = (section: FormSection) =>
    serverError?.section === section ? (
      <div
        className="rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
        role="alert"
      >
        {serverError.message}
      </div>
    ) : null

  return (
    <Page className="max-w-[1150px]">
      <BackLink
        onClick={() =>
          go(
            mode === 'edit' && assignment
              ? paths.teacher.taskDetail(assignment.id)
              : paths.teacher.tasks,
          )
        }
      >
        {mode === 'edit' ? 'Kembali ke Detail Tugas' : 'Kembali ke Tugas'}
      </BackLink>

      <PageHeader
        copy="Susun tugas, atur tenggat dan batas waktu, lalu simpan sebagai draf."
        eyebrow={mode === 'create' ? 'TUGAS BARU' : 'PENGELOLAAN TUGAS'}
        title={mode === 'create' ? 'Buat tugas' : 'Ubah draf tugas'}
      />

      <form className="space-y-0" noValidate onSubmit={(event) => void submit(event)}>
        <section className="grid grid-cols-[220px_1fr] gap-[40px] border-t border-line py-[28px] max-[760px]:grid-cols-1 max-[760px]:gap-2">
          <div>
            <span className="font-heading text-[10px] font-extrabold text-brand">
              01
            </span>
            <h2 className="my-[5px] font-heading text-[17px]">
              Informasi dasar
            </h2>
          </div>
          <div className="flex flex-col gap-[13px]">
            {locked && (
              <div
                className="flex items-center gap-[7px] rounded-[7px] bg-amber-soft p-[10px] text-[9px] text-amber"
                role="status"
              >
                <Icon name="info" size={18} />
                Tugas yang sudah diterbitkan atau ditutup tidak dapat diubah.
              </div>
            )}
            {sectionAlert('details')}
            {errors.details.length > 0 && (
              <ul
                className="m-0 list-inside list-disc rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
                role="alert"
              >
                {errors.details.map((message) => (
                  <li key={message}>{message}</li>
                ))}
              </ul>
            )}
            <label className="text-[10px] font-bold">
              Judul tugas
              <input
                className={fieldClass}
                disabled={locked}
                maxLength={200}
                onChange={(event) => setTitle(event.target.value)}
                value={title}
              />
            </label>
            <div className="grid grid-cols-2 gap-3 max-[760px]:grid-cols-1">
              <label className="text-[10px] font-bold">
                Kelas
                <select
                  className={fieldClass}
                  disabled={locked}
                  onChange={(event) => setClassId(event.target.value)}
                  value={classId}
                >
                  <option value="">Pilih kelas</option>
                  {classOptions.map((classroom) => (
                    <option key={classroom.id} value={classroom.id}>
                      {classroom.name}
                    </option>
                  ))}
                  {assignment &&
                    !classOptions.some(
                      (classroom) => classroom.id === assignment.class_id,
                    ) && (
                      <option value={assignment.class_id}>
                        {assignment.class_name}
                      </option>
                    )}
                </select>
                {classOptions.length === 0 && (
                  <small className="mt-1 block font-normal text-muted">
                    Belum ada kelas yang dapat dipilih.
                  </small>
                )}
              </label>
              <label className="text-[10px] font-bold">
                Tenggat
                <input
                  className={fieldClass}
                  disabled={locked}
                  onChange={(event) => setDueAt(event.target.value)}
                  required
                  type="datetime-local"
                  value={dueAt}
                />
              </label>
            </div>
            <label className="text-[10px] font-bold">
              Instruksi
              <textarea
                className={fieldClass}
                disabled={locked}
                onChange={(event) => setInstructions(event.target.value)}
                rows={4}
                value={instructions}
              />
            </label>
            <label className="flex items-center justify-between rounded-lg border border-line bg-surface p-3">
              <span>
                <b className="block text-[10px]">Batasi waktu pengerjaan</b>
                <small className="mt-[2px] block text-[8px] font-normal text-muted">
                  Timer dimulai saat siswa membuka tugas.
                </small>
              </span>
              <input
                checked={limited}
                className="h-[17px] w-[17px] accent-brand"
                disabled={locked}
                onChange={(event) => setLimited(event.target.checked)}
                type="checkbox"
              />
            </label>
            {limited && (
              <label className="text-[10px] font-bold">
                Batas waktu (menit)
                <input
                  className={fieldClass}
                  disabled={locked}
                  min="1"
                  onChange={(event) => setTimeLimit(event.target.value)}
                  type="number"
                  value={timeLimit}
                />
              </label>
            )}
          </div>
        </section>

        <section className="grid grid-cols-[220px_1fr] gap-[40px] border-t border-line py-[28px] max-[760px]:grid-cols-1 max-[760px]:gap-2">
          <div>
            <span className="font-heading text-[10px] font-extrabold text-brand">
              02
            </span>
            <h2 className="my-[5px] font-heading text-[17px]">Soal</h2>
            <p className="text-[9px] text-muted">
              Tambah, hapus, dan urutkan soal.
            </p>
          </div>
          <div className="flex flex-col gap-3">
            {sectionAlert('questions')}
            {items.map((question, index) => (
              <article
                className="rounded-[10px] border border-line bg-surface p-4"
                key={question.id}
              >
                <header className="mb-3 flex items-center justify-between">
                  <span className="font-heading text-[9px] font-extrabold tracking-[0.1em] text-brand">
                    SOAL {index + 1}
                  </span>
                  <div className="flex gap-2">
                    <button
                      className="border-0 bg-transparent text-[8px] font-bold text-brand disabled:text-[#a9b1ad]"
                      disabled={locked || index === 0}
                      onClick={() => moveQuestion(index, -1)}
                      type="button"
                    >
                      Naik
                    </button>
                    <button
                      className="border-0 bg-transparent text-[8px] font-bold text-brand disabled:text-[#a9b1ad]"
                      disabled={locked || index === items.length - 1}
                      onClick={() => moveQuestion(index, 1)}
                      type="button"
                    >
                      Turun
                    </button>
                    <button
                      className="border-0 bg-transparent text-[8px] font-bold text-danger disabled:text-[#a9b1ad]"
                      disabled={locked || items.length === 1}
                      onClick={() =>
                        setItems((current) =>
                          current.filter((item) => item.id !== question.id),
                        )
                      }
                      type="button"
                    >
                      Hapus
                    </button>
                  </div>
                </header>
                <div className="mb-[13px] grid grid-cols-4 gap-[3px] rounded-[7px] bg-[#f0f3f1] p-[3px] max-[760px]:grid-cols-2">
                  {(
                    ['Essay', 'Kode', 'Query', 'Jawaban Singkat'] as QuestionKind[]
                  ).map((kind) => (
                    <button
                      className={
                        question.kind === kind
                          ? 'rounded-[5px] border-0 bg-surface p-[7px_5px] text-[8px] font-bold text-brand shadow-[0_1px_4px_rgba(21,59,46,0.1)]'
                          : 'rounded-[5px] border-0 bg-transparent p-[7px_5px] text-[8px] font-bold text-muted'
                      }
                      disabled={locked}
                      key={kind}
                      onClick={() =>
                        updateQuestion(question.id, {
                          kind,
                          language:
                            kind === question.kind
                              ? question.language
                              : kind === 'Query'
                                ? 'SQL'
                                : '',
                        })
                      }
                      type="button"
                    >
                      {kind}
                    </button>
                  ))}
                </div>
                <label className="block text-[9px] font-bold">
                  Pertanyaan
                  <textarea
                    className="mt-[5px] block w-full rounded-[7px] border border-line bg-[#fafcfb] p-[9px] disabled:bg-[#f2f4f3] disabled:text-muted"
                    disabled={locked}
                    onChange={(event) =>
                      updateQuestion(question.id, { prompt: event.target.value })
                    }
                    rows={3}
                    value={question.prompt}
                  />
                </label>
                <div className="mt-[10px] grid grid-cols-2 gap-[10px] max-[760px]:grid-cols-1">
                  <label className="block text-[9px] font-bold">
                    Bobot
                    <input
                      className="mt-[5px] block w-full rounded-[7px] border border-line bg-[#fafcfb] p-[9px] disabled:bg-[#f2f4f3] disabled:text-muted"
                      disabled={locked}
                      min="0"
                      onChange={(event) =>
                        updateQuestion(question.id, {
                          weight: event.target.value,
                        })
                      }
                      type="number"
                      value={question.weight}
                    />
                  </label>
                  {(question.kind === 'Kode' || question.kind === 'Query') && (
                    <label className="block text-[9px] font-bold">
                      Bahasa
                      <select
                        className="mt-[5px] block w-full rounded-[7px] border border-line bg-[#fafcfb] p-[9px] disabled:bg-[#f2f4f3] disabled:text-muted"
                        disabled={locked}
                        onChange={(event) =>
                          updateQuestion(question.id, {
                            language: event.target.value,
                          })
                        }
                        value={question.language}
                      >
                        <option value="">Pilih bahasa</option>
                        {(question.kind === 'Query'
                          ? ['SQL']
                          : ['Python', 'JavaScript', 'Java', 'C++', 'PHP', 'Go']
                        ).map((language) => (
                          <option key={language} value={language}>
                            {language}
                          </option>
                        ))}
                      </select>
                    </label>
                  )}
                </div>
                {question.kind === 'Jawaban Singkat' && (
                  <div className="mt-[10px] grid grid-cols-2 gap-[10px] max-[760px]:grid-cols-1">
                    <label className="block text-[9px] font-bold">
                      Kunci jawaban
                      <input
                        className="mt-[5px] block w-full rounded-[7px] border border-line bg-[#fafcfb] p-[9px] disabled:bg-[#f2f4f3] disabled:text-muted"
                        disabled={locked}
                        onChange={(event) =>
                          updateQuestion(question.id, { key: event.target.value })
                        }
                        value={question.key}
                      />
                    </label>
                    <label className="block text-[9px] font-bold">
                      Kata kunci alternatif
                      <input
                        className="mt-[5px] block w-full rounded-[7px] border border-line bg-[#fafcfb] p-[9px] disabled:bg-[#f2f4f3] disabled:text-muted"
                        disabled={locked}
                        onChange={(event) =>
                          updateQuestion(question.id, {
                            alternatives: event.target.value,
                          })
                        }
                        placeholder="Pisahkan dengan titik koma"
                        value={question.alternatives}
                      />
                    </label>
                  </div>
                )}
                {errors.questions[question.id]?.length ? (
                  <ul
                    className="mb-0 mt-3 list-inside list-disc rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
                    role="alert"
                  >
                    {errors.questions[question.id].map((message) => (
                      <li key={message}>{message}</li>
                    ))}
                  </ul>
                ) : null}
              </article>
            ))}
            {errors.questions[0]?.map((message) => (
              <div
                className="rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
                key={message}
                role="alert"
              >
                {message}
              </div>
            ))}
            <Button
              className="self-start"
              disabled={locked}
              onClick={addQuestion}
              variant="secondary"
            >
              <Icon name="plus" size={16} /> Tambah soal
            </Button>
          </div>
        </section>

        <section className="grid grid-cols-[220px_1fr] gap-[40px] border-t border-line py-[28px] max-[760px]:grid-cols-1 max-[760px]:gap-2">
          <div>
            <span className="font-heading text-[10px] font-extrabold text-brand">
              03
            </span>
            <h2 className="my-[5px] font-heading text-[17px]">
              Ambang tempel
            </h2>
          </div>
          <div className="flex flex-col gap-[13px]">
            {sectionAlert('thresholds')}
            {errors.thresholds.map((message) => (
              <div
                className="rounded-lg bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]"
                key={message}
                role="alert"
              >
                {message}
              </div>
            ))}
            <p className="m-0 text-[9px] text-muted">
              Nilai awal dimuat dari pengaturan tugas. Ubah bila diperlukan.
            </p>
            <div className="grid grid-cols-2 gap-3 max-[760px]:grid-cols-1">
              <label className="relative text-[10px] font-bold">
                Level Tinggi mulai dari
                <input
                  className="mt-[6px] block w-full rounded-lg border border-line p-[10px] pr-8 disabled:bg-[#f2f4f3]"
                  disabled={locked}
                  max="100"
                  min="0"
                  onChange={(event) => setPasteHigh(Number(event.target.value))}
                  type="number"
                  value={pasteHigh}
                />
                <i className="absolute bottom-[11px] right-[11px] not-italic text-muted">
                  %
                </i>
              </label>
              <label className="relative text-[10px] font-bold">
                Level Sedang mulai dari
                <input
                  className="mt-[6px] block w-full rounded-lg border border-line p-[10px] pr-8 disabled:bg-[#f2f4f3]"
                  disabled={locked}
                  max="100"
                  min="0"
                  onChange={(event) =>
                    setPasteMedium(Number(event.target.value))
                  }
                  type="number"
                  value={pasteMedium}
                />
                <i className="absolute bottom-[11px] right-[11px] not-italic text-muted">
                  %
                </i>
              </label>
            </div>
          </div>
        </section>

        <div className="flex justify-end gap-2 border-t border-line pt-[18px]">
          <Button
            disabled={saving}
            onClick={() =>
              go(
                mode === 'edit' && assignment
                  ? paths.teacher.taskDetail(assignment.id)
                  : paths.teacher.tasks,
              )
            }
            variant="secondary"
          >
            Batal
          </Button>
          <Button disabled={locked || saving} type="submit">
            {saving
              ? 'Menyimpan...'
              : mode === 'edit'
                ? 'Simpan perubahan'
                : 'Simpan sebagai Draf'}
          </Button>
        </div>
      </form>
    </Page>
  )
}
