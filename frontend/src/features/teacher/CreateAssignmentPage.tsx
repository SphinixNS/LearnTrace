import { useState } from 'react'
import { useParams } from 'react-router-dom'
import { parseRecordId, paths } from '../../app/paths'
import type { QuestionKind } from '../../app/types'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { BackLink } from '../../components/app/links'
import { Page, PageHeader } from '../../components/app/Page'
import { ResourceState } from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type { TeacherAssignmentDetail } from '../../lib/types'
import { useResource } from '../../lib/useResource'

type BuilderQuestion = {
  id: number
  kind: QuestionKind
  prompt: string
  weight: number
  language: string
  key: string
  alternatives: string
}

export function CreateAssignmentPage({
  mode = 'create',
}: {
  mode?: 'create' | 'edit'
}) {
  const { assignmentId } = useParams()
  const id = parseRecordId(assignmentId)
  const resource = useResource<TeacherAssignmentDetail>(
    mode === 'edit' && id ? endpoints.teacher.assignment(id) : null,
  )
  if (mode === 'edit' && resource.status !== 'ready') {
    return <ResourceState emptyTitle="Detail tugas kosong" resource={resource} />
  }
  const assignment =
    resource.status === 'ready' ? resource.data : undefined
  return (
    <AssignmentEditor
      assignment={assignment}
      key={assignment?.id ?? 'new'}
      mode={mode}
    />
  )
}

function blankQuestion(): BuilderQuestion {
  return {
    id: 1,
    kind: 'Essay',
    prompt: '',
    weight: 100,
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
    weight: question.weight,
    language: question.language ?? '',
    key: question.answer_key ?? '',
    alternatives: question.alt_keywords.join('; '),
  }))
}

function localDateTime(value: string | undefined) {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  const pad = (part: number) => String(part).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function AssignmentEditor({
  mode,
  assignment,
}: {
  mode: 'create' | 'edit'
  assignment: TeacherAssignmentDetail | undefined
}) {
  const go = useGo()
  const [items, setItems] = useState<BuilderQuestion[]>(() =>
    editorQuestions(assignment),
  )
  const [title, setTitle] = useState(assignment?.title ?? '')
  const [className, setClassName] = useState(assignment?.class_name ?? '')
  const [subjectName] = useState(assignment?.subject_name ?? '')
  const [instructions, setInstructions] = useState(
    assignment?.instructions ?? '',
  )
  const [dueAt, setDueAt] = useState(localDateTime(assignment?.due_at))
  const [timeLimit, setTimeLimit] = useState(
    assignment?.time_limit_minutes == null
      ? ''
      : String(assignment.time_limit_minutes),
  )
  const [limited, setLimited] = useState(
    assignment ? assignment.time_limit_minutes != null : true,
  )
  const [advanced, setAdvanced] = useState(false)
  const [aiReference, setAiReference] = useState(true)
  const [highThreshold, setHighThreshold] = useState(90)
  const [mediumThreshold, setMediumThreshold] = useState(80)
  const totalWeight = items.reduce((sum, item) => sum + item.weight, 0)
  const thresholdInvalid = highThreshold <= mediumThreshold
  const locked = assignment?.status === 'published'

  const updateQuestion = (id: number, patch: Partial<BuilderQuestion>) =>
    setItems((current) =>
      current.map((item) => (item.id === id ? { ...item, ...patch } : item)),
    )

  const addQuestion = () =>
    setItems((current) => [
      ...current,
      {
        id: Date.now(),
        kind: 'Essay',
        prompt: '',
        weight: 10,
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

  const fieldClass =
    'mt-[6px] block w-full rounded-lg border border-line bg-surface p-[10px] disabled:bg-[#f2f4f3] disabled:text-muted'

  return (
    <Page className="max-w-[1150px]">
      <BackLink onClick={() => go(paths.teacher.tasks)}>Kembali ke Tugas</BackLink>

      <PageHeader
        copy="Susun soal tertulis dan atur waktu pengerjaan."
        eyebrow={mode === 'create' ? 'TUGAS BARU' : 'PENGELOLAAN TUGAS'}
        title={mode === 'create' ? 'Buat tugas tertulis' : 'Edit tugas'}
      />

      <form
        onSubmit={(event) => {
          event.preventDefault()
          go(paths.teacher.tasks)
        }}
      >
        <section className="grid grid-cols-[220px_1fr] gap-[40px] border-t border-line py-[28px] max-[760px]:grid-cols-1 max-[760px]:gap-2">
          <div>
            <span className="font-heading text-[10px] font-extrabold text-brand">
              01
            </span>
            <h2 className="my-[5px] font-heading text-[17px]">Informasi dasar</h2>
            <p className="text-[9px] text-muted">
              Informasi utama dan waktu pengerjaan.
            </p>
          </div>
          <div className="flex flex-col gap-[13px]">
            {locked && (
              <div className="flex items-center gap-[7px] rounded-[7px] bg-amber-soft p-[10px] text-[9px] text-amber">
                <Icon name="info" size={18} />
                Soal terkunci karena sudah ada siswa yang mulai mengerjakan.
              </div>
            )}
            <label className="text-[10px] font-bold">
              Judul tugas
              <input
                className={fieldClass}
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
                  onChange={(event) => setClassName(event.target.value)}
                  value={className}
                >
                  <option value="">Pilih kelas</option>
                  {className && <option value={className}>{className}</option>}
                </select>
              </label>
              <label className="text-[10px] font-bold">
                Deadline
                <input
                  className={fieldClass}
                  onChange={(event) => setDueAt(event.target.value)}
                  type="datetime-local"
                  value={dueAt}
                />
              </label>
            </div>
            <label className="text-[10px] font-bold">
              Mapel
              <input className={fieldClass} disabled value={subjectName} />
            </label>
            <label className="text-[10px] font-bold">
              Instruksi umum
              <textarea
                className={fieldClass}
                onChange={(event) => setInstructions(event.target.value)}
                rows={4}
                value={instructions}
              />
            </label>
            <label className="flex items-center justify-between rounded-lg border border-line bg-surface p-3">
              <span>
                <b className="block text-[10px]">Batasi durasi pengerjaan</b>
                <small className="mt-[2px] block text-[8px] font-normal text-muted">
                  Timer dimulai saat siswa membuka workspace.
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
                Durasi pengerjaan (menit)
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
              Tambah soal dan tentukan format jawabannya.
            </p>
          </div>
          <div className="flex flex-col gap-3">
            <div className="mb-3 flex flex-col items-start gap-2">
              <b className="text-[12px]">Total bobot: {totalWeight}</b>
              {totalWeight !== 100 && (
                <span className="flex items-center gap-[7px] rounded-[7px] bg-amber-soft p-[10px] text-[9px] text-amber">
                  Total bobot belum 100. Nilai akhir tetap dihitung dari jumlah
                  bobot.
                </span>
              )}
            </div>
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
                  {(['Essay', 'Kode', 'Query', 'Jawaban Singkat'] as QuestionKind[]).map(
                    (kind) => (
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
                              kind === 'Query'
                                ? 'SQL'
                                : kind === 'Kode'
                                  ? 'Python'
                                  : '',
                          })
                        }
                        type="button"
                      >
                        {kind}
                      </button>
                    ),
                  )}
                </div>
                <label className="block text-[9px] font-bold">
                  Teks soal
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
                    Bobot nilai
                    <input
                      className="mt-[5px] block w-full rounded-[7px] border border-line bg-[#fafcfb] p-[9px] disabled:bg-[#f2f4f3] disabled:text-muted"
                      disabled={locked}
                      min="1"
                      onChange={(event) =>
                        updateQuestion(question.id, {
                          weight: Number(event.target.value),
                        })
                      }
                      type="number"
                      value={question.weight}
                    />
                  </label>
                  {question.kind === 'Kode' && (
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
                        {['Python', 'JavaScript', 'Java', 'C++', 'PHP', 'Go'].map(
                          (language) => (
                            <option key={language}>{language}</option>
                          ),
                        )}
                      </select>
                    </label>
                  )}
                  {question.kind === 'Query' && (
                    <label className="block text-[9px] font-bold">
                      Bahasa
                      <input
                        className="mt-[5px] block w-full rounded-[7px] border border-line bg-[#fafcfb] p-[9px] disabled:bg-[#f2f4f3] disabled:text-muted"
                        disabled
                        value="SQL"
                      />
                    </label>
                  )}
                </div>
                {question.kind === 'Jawaban Singkat' && (
                  <div className="grid grid-cols-2 gap-[10px] max-[760px]:grid-cols-1">
                    <label className="mt-[10px] block text-[9px] font-bold">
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
                    <label className="mt-[10px] block text-[9px] font-bold">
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
                    <small className="text-[7px] text-muted max-[760px]:col-span-1 col-span-2">
                      Jawaban akan dinilai otomatis dan tetap dapat diubah guru.
                    </small>
                  </div>
                )}
              </article>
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
              Pencatatan aktivitas
            </h2>
            <p className="text-[9px] text-muted">
              Informasi transparansi yang selalu berlaku.
            </p>
          </div>
          <div className="flex flex-col gap-[13px]">
            <div className="flex items-start gap-3 rounded-[10px] border border-[#cfe1d8] bg-brand-soft p-[17px]">
              <span className="flex h-[38px] w-[38px] items-center justify-center rounded-lg bg-brand text-white">
                <Icon name="eye" size={20} />
              </span>
              <div>
                <h3 className="mb-1 mt-0 font-heading text-[12px]">
                  Aktivitas selalu dicatat
                </h3>
                <p className="m-0 text-[9px] leading-[1.6] text-[#587066]">
                  Pengetikan, penghapusan, teks yang ditempel beserta isinya, dan
                  perpindahan tab atau blur dicatat. Siswa menerima penjelasan
                  transparan sebelum mulai mengerjakan.
                </p>
              </div>
            </div>
            <button
              className="flex items-center justify-between rounded-[9px] border border-line bg-surface p-[13px] text-left disabled:opacity-45"
              disabled={locked}
              onClick={() => setAdvanced((value) => !value)}
              type="button"
            >
              <span>
                <b className="block text-[10px]">Pengaturan lanjutan</b>
                <small className="mt-[2px] block text-[8px] text-muted">
                  Sesuaikan ambang indikator untuk tugas ini.
                </small>
              </span>
              <Icon name="chevron" size={18} />
            </button>
            {advanced && (
              <div className="rounded-[9px] border border-line bg-surface p-[17px]">
                <p className="m-0 text-[9px] text-muted">
                  Nilai awal dari pengaturan sistem. Ubah hanya untuk tugas ini.
                </p>
                <section className="mt-[17px] border-t border-line pt-[17px]">
                  <h3 className="font-heading text-[12px]">
                    Ambang kemiripan antar siswa
                  </h3>
                  <div className="grid grid-cols-2 gap-3 max-[760px]:grid-cols-1">
                    <label className="relative text-[10px] font-bold">
                      Level Tinggi mulai dari
                      <input
                        className="mt-[6px] block w-full rounded-lg border border-line p-[10px] pr-8"
                        max="100"
                        min="0"
                        onChange={(event) =>
                          setHighThreshold(Number(event.target.value))
                        }
                        type="number"
                        value={highThreshold}
                      />
                      <i className="absolute bottom-[11px] right-[11px] not-italic text-muted">
                        %
                      </i>
                    </label>
                    <label className="relative text-[10px] font-bold">
                      Level Sedang mulai dari
                      <input
                        className="mt-[6px] block w-full rounded-lg border border-line p-[10px] pr-8"
                        max="100"
                        min="0"
                        onChange={(event) =>
                          setMediumThreshold(Number(event.target.value))
                        }
                        type="number"
                        value={mediumThreshold}
                      />
                      <i className="absolute bottom-[11px] right-[11px] not-italic text-muted">
                        %
                      </i>
                    </label>
                  </div>
                  {thresholdInvalid && (
                    <div className="mt-[7px] text-[8px] font-bold text-danger">
                      Tinggi harus lebih besar dari Sedang.
                    </div>
                  )}
                  <p className="text-[8px] text-muted">
                    Di bawah ambang Sedang pasangan jawaban tidak ditandai.
                  </p>
                  <div className="flex items-center gap-[7px] rounded-[7px] bg-amber-soft p-[9px] text-[8px] text-amber">
                    <Icon name="info" size={16} />
                    Soal kode atau query pendek sering mirip secara wajar. Naikkan
                    ambang untuk soal seperti itu.
                  </div>
                </section>
                <section className="mt-[17px] border-t border-line pt-[17px]">
                  <h3 className="font-heading text-[12px]">Ambang teks ditempel</h3>
                  <div className="grid grid-cols-2 gap-3 max-[760px]:grid-cols-1">
                    <label className="relative text-[10px] font-bold">
                      Level Tinggi mulai dari
                      <input
                        className="mt-[6px] block w-full rounded-lg border border-line p-[10px] pr-8"
                        defaultValue="70"
                        max="100"
                        min="0"
                        type="number"
                      />
                      <i className="absolute bottom-[11px] right-[11px] not-italic text-muted">
                        %
                      </i>
                    </label>
                    <label className="relative text-[10px] font-bold">
                      Level Sedang mulai dari
                      <input
                        className="mt-[6px] block w-full rounded-lg border border-line p-[10px] pr-8"
                        defaultValue="30"
                        max="100"
                        min="0"
                        type="number"
                      />
                      <i className="absolute bottom-[11px] right-[11px] not-italic text-muted">
                        %
                      </i>
                    </label>
                  </div>
                </section>
              </div>
            )}
          </div>
        </section>

        <section className="grid grid-cols-[220px_1fr] gap-[40px] border-t border-line py-[28px] max-[760px]:grid-cols-1 max-[760px]:gap-2">
          <div>
            <span className="font-heading text-[10px] font-extrabold text-brand">
              04
            </span>
            <h2 className="my-[5px] font-heading text-[17px]">
              Pembanding jawaban AI
            </h2>
            <p className="text-[9px] text-muted">
              Buat referensi pada saat tugas diterbitkan.
            </p>
          </div>
          <div className="flex flex-col gap-[13px]">
            <label className="flex items-center justify-between rounded-lg border border-line bg-surface p-3">
              <span>
                <b className="block text-[10px]">
                  Buat jawaban referensi AI saat tugas diterbitkan
                </b>
                <small className="mt-[2px] block text-[8px] font-normal text-muted">
                  Referensi menjadi salah satu pembanding netral bagi guru.
                </small>
              </span>
              <input
                checked={aiReference}
                className="h-[17px] w-[17px] accent-brand"
                disabled={locked}
                onChange={(event) => setAiReference(event.target.checked)}
                type="checkbox"
              />
            </label>
            {aiReference && (
              <div className="rounded-[9px] border border-line bg-surface p-[14px]">
                <span className="text-[9px] font-bold">Model referensi</span>
                <div className="my-2 mb-3 flex flex-wrap gap-[6px]">
                  {['NusaText', 'Cakra AI', 'RuangLM', 'Aksara Pro', 'Lentera'].map(
                    (model) => (
                      <Badge key={model} tone="neutral">
                        {model}
                      </Badge>
                    ),
                  )}
                </div>
                <p className="flex items-start gap-[6px] text-[8px] leading-[1.5] text-muted">
                  <Icon name="info" size={16} /> Hanya teks soal yang dikirim ke AI,
                  bukan jawaban siswa. Berlaku untuk soal Essay, Kode, dan Query.
                </p>
              </div>
            )}
          </div>
        </section>

        <div className="flex justify-end gap-2 border-t border-line pt-[18px]">
          <Button onClick={() => go(paths.teacher.tasks)} variant="secondary">
            {mode === 'edit' ? 'Batal' : 'Simpan sebagai Draf'}
          </Button>
          <Button disabled={thresholdInvalid} type="submit">
            {mode === 'edit' ? 'Simpan perubahan' : 'Terbitkan tugas'}
          </Button>
        </div>
      </form>
    </Page>
  )
}
