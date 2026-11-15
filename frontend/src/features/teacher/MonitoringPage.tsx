import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { parseRecordId, paths } from '../../app/paths'
import type { IndicatorLevel } from '../../app/types'
import { useGo } from '../../app/useGo'
import { Avatar } from '../../components/app/Avatar'
import { Badge, LevelBadge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { IndicatorNote } from '../../components/app/IndicatorNote'
import { BackLink } from '../../components/app/links'
import { Modal } from '../../components/app/Modal'
import { Page, PageHeader } from '../../components/app/Page'
import { ErrorState, LoadingState, ResourceState } from '../../components/app/states'
import { api, errorMessage } from '../../lib/api'
import { endpoints } from '../../lib/endpoints'
import type {
  AssignmentDetail,
  Paginated,
  TeacherSimilarityItem,
  TeacherSubmissionRow,
} from '../../lib/types'
import {
  findTeacherSubmissionId,
  listAllTeacherSimilarities,
} from '../../lib/teacherSimilarity'
import { useResource } from '../../lib/useResource'

const PAGE_LIMIT = 20

type StatusFilter = 'Semua' | 'in_progress' | 'submitted' | 'graded' | 'not_started'

type Notice = {
  tone: 'success' | 'error'
  message: string
}

function statusLabel(status: TeacherSubmissionRow['status']) {
  if (status === 'in_progress') return 'Sedang Dikerjakan'
  if (status === 'submitted') return 'Sudah Submit'
  if (status === 'graded') return 'Sudah Dinilai'
  return 'Belum Mulai'
}

function statusTone(status: TeacherSubmissionRow['status']) {
  if (status === 'submitted') return 'green'
  if (status === 'in_progress') return 'blue'
  if (status === 'graded') return 'purple'
  return 'neutral'
}

// Server sudah mengirim level sebagai rendah/sedang/tinggi; frontend hanya
// merapikan huruf awal untuk ditampilkan, bukan menghitung ulang.
function levelLabel(level: string): IndicatorLevel {
  if (level === 'tinggi') return 'Tinggi'
  if (level === 'sedang') return 'Sedang'
  return 'Rendah'
}

function formatDateTime(value: string | null) {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime())
    ? '—'
    : new Intl.DateTimeFormat('id-ID', {
        dateStyle: 'medium',
        timeStyle: 'short',
      }).format(date)
}

function formatScore(row: TeacherSubmissionRow) {
  // Nilai hanya bermakna setelah pengerjaan dinilai; samakan dengan CSV server.
  if (row.status !== 'graded' || row.total_score === null) return '—'
  return new Intl.NumberFormat('id-ID', { maximumFractionDigits: 2 }).format(
    row.total_score,
  )
}

export function MonitoringPage() {
  const { assignmentId } = useParams()
  const id = parseRecordId(assignmentId)
  const go = useGo()
  const [filter, setFilter] = useState<StatusFilter>('Semua')
  const [searchInput, setSearchInput] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const [exporting, setExporting] = useState(false)
  const [notice, setNotice] = useState<Notice | null>(null)
  const [similaritiesOpen, setSimilaritiesOpen] = useState(false)

  // Pencarian ditunda sebentar supaya server tidak dipanggil pada setiap ketukan.
  useEffect(() => {
    const timer = window.setTimeout(() => {
      setSearch(searchInput.trim())
      setPage(1)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [searchInput])

  useEffect(() => {
    if (!notice) return
    const timer = window.setTimeout(
      () => setNotice(null),
      notice.tone === 'error' ? 7000 : 3500,
    )
    return () => window.clearTimeout(timer)
  }, [notice])

  const params = new URLSearchParams()
  if (filter !== 'Semua') params.set('status', filter)
  if (search) params.set('search', search)
  params.set('page', String(page))
  params.set('limit', String(PAGE_LIMIT))

  const listPath = id
    ? `${endpoints.teacher.assignmentSubmissions(id)}?${params.toString()}`
    : null
  const assignmentResource = useResource<AssignmentDetail>(
    id ? endpoints.teacher.assignment(id) : null,
  )
  const submissionsResource =
    useResource<Paginated<TeacherSubmissionRow>>(listPath)

  if (assignmentResource.status !== 'ready') {
    return (
      <ResourceState
        emptyTitle="Detail tugas kosong"
        resource={assignmentResource}
      />
    )
  }

  const assignment = assignmentResource.data
  const submissions =
    submissionsResource.status === 'ready' ? submissionsResource.data.items : []
  const total =
    submissionsResource.status === 'ready' ? submissionsResource.data.total : 0
  const totalPages = Math.max(1, Math.ceil(total / PAGE_LIMIT))
  const hasFilter = filter !== 'Semua' || searchInput.trim() !== ''
  const assignmentStatus =
    assignment.status === 'published'
      ? 'Terbit'
      : assignment.status === 'closed'
        ? 'Ditutup'
        : 'Draf'

  const exportCsv = async () => {
    if (!id) return
    setExporting(true)
    setNotice(null)
    try {
      // Berkas dibuat server; frontend hanya menyimpan respons yang diterima.
      await api.download(endpoints.teacher.assignmentExportCsv(id))
      setNotice({
        tone: 'success',
        message: 'Berkas CSV berhasil diunduh.',
      })
    } catch (error) {
      setNotice({ tone: 'error', message: errorMessage(error) })
    } finally {
      setExporting(false)
    }
  }

  return (
    <Page>
      <BackLink onClick={() => go(paths.teacher.tasks)}>
        Kembali ke Tugas
      </BackLink>

      <PageHeader
        action={
          <div className="flex flex-wrap gap-2">
            <Button
              disabled={!id}
              onClick={() => setSimilaritiesOpen(true)}
              variant="secondary"
            >
              Kemiripan
            </Button>
            <Button
              disabled={exporting}
              onClick={() => void exportCsv()}
              variant="secondary"
            >
              <Icon name="clipboard" size={16} />
              {exporting ? 'Menyiapkan CSV...' : 'Ekspor CSV'}
            </Button>
          </div>
        }
        copy={`${assignment.class_name} · ${assignment.subject_name} · ${assignmentStatus} · Tenggat ${formatDateTime(assignment.due_at)}`}
        eyebrow="PEMANTAUAN TUGAS"
        title={assignment.title}
      />

      {notice ? (
        notice.tone === 'error' ? (
          <ErrorState compact title="Ekspor gagal.">
            {notice.message}
          </ErrorState>
        ) : (
          <div
            className="mb-[13px] flex items-center gap-2 rounded-lg border border-[#c9e1d5] bg-brand-soft px-[12px] py-[10px] text-[9px] text-brand"
            role="status"
          >
            <Icon name="check" size={16} />
            {notice.message}
          </div>
        )
      ) : null}

      <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
        <div className="flex items-center justify-between p-5 max-[760px]:flex-col max-[760px]:items-stretch max-[760px]:gap-3">
          <div>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              STATUS SISWA
            </span>
            <h2 className="m-0 font-heading text-[17px]">
              Aktivitas pengerjaan
            </h2>
          </div>
          <div className="flex items-center gap-[13px] max-[760px]:flex-col max-[760px]:items-stretch">
            <div className="flex items-center gap-1 overflow-x-auto">
              {(
                [
                  ['Semua', 'Semua'],
                  ['in_progress', 'Dikerjakan'],
                  ['submitted', 'Dikumpulkan'],
                  ['graded', 'Dinilai'],
                  ['not_started', 'Belum mulai'],
                ] as const
              ).map(([value, label]) => (
                <button
                  className={
                    filter === value
                      ? 'whitespace-nowrap rounded-[7px] border-0 bg-brand-soft px-[12px] py-[9px] text-[10px] font-bold text-brand'
                      : 'whitespace-nowrap rounded-[7px] border-0 bg-transparent px-[12px] py-[9px] text-[10px] font-bold text-muted'
                  }
                  key={value}
                  onClick={() => {
                    setFilter(value)
                    setPage(1)
                  }}
                  type="button"
                >
                  {label}
                </button>
              ))}
            </div>
            <label className="flex w-full max-w-[280px] items-center gap-2 rounded-lg border border-line bg-surface px-[11px] text-muted max-[760px]:max-w-none">
              <Icon name="search" size={17} />
              <input
                aria-label="Cari nama siswa"
                className="h-[38px] w-full border-0 bg-transparent text-[11px] outline-none"
                onChange={(event) => setSearchInput(event.target.value)}
                placeholder="Cari siswa..."
                value={searchInput}
              />
            </label>
          </div>
        </div>

        {submissionsResource.status === 'loading' ? (
          <div className="flex min-h-[230px] items-center justify-center p-6">
            <LoadingState className="max-w-[320px]">
              Memuat data pengerjaan...
            </LoadingState>
          </div>
        ) : submissionsResource.status === 'error' ||
          submissionsResource.status === 'not_found' ? (
          <div className="flex min-h-[230px] items-center justify-center p-6">
            <ErrorState
              action={
                <Button
                  onClick={submissionsResource.retry}
                  variant="secondary"
                >
                  Coba lagi
                </Button>
              }
              className="w-full max-w-[320px]"
              title="Data pengerjaan gagal dimuat."
            >
              {submissionsResource.status === 'error'
                ? submissionsResource.error
                : 'Data pengerjaan tidak ditemukan.'}
            </ErrorState>
          </div>
        ) : submissions.length === 0 ? (
          <div className="flex min-h-[230px] flex-col items-center justify-center p-5 text-center text-muted">
            <Icon name="user" size={24} />
            <b className="mt-2 block text-[11px] text-ink">
              Belum ada siswa yang mengumpulkan
            </b>
            <span className="mt-[3px] block text-[8px]">
              {hasFilter
                ? 'Tidak ada siswa yang cocok dengan filter atau pencarian ini.'
                : 'Siswa akan muncul di sini setelah mengumpulkan tugas.'}
            </span>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table>
              <thead>
                <tr>
                  <th>Nama siswa</th>
                  <th>Status</th>
                  <th>Waktu submit</th>
                  <th>Nilai</th>
                  <th>Rasio tempel</th>
                  <th>Level</th>
                  <th>Aksi</th>
                </tr>
              </thead>
              <tbody>
                {submissions.map((submission) => {
                  const submissionId = submission.submission_id
                  const canReview =
                    submissionId !== null && submission.status !== 'not_started'
                  const pastePercent = Math.round(submission.paste_ratio * 100)
                  const level = levelLabel(submission.level)
                  const openReview = () => {
                    if (submissionId !== null) {
                      go(paths.teacher.review(submissionId))
                    }
                  }
                  return (
                    <tr
                      className={
                        canReview
                          ? 'cursor-pointer hover:bg-[#f9fbfa]'
                          : undefined
                      }
                      key={submissionId ?? `student-${submission.student_id}`}
                      onClick={canReview ? openReview : undefined}
                      onKeyDown={
                        canReview
                          ? (event) => {
                              if (event.key === 'Enter' || event.key === ' ') {
                                event.preventDefault()
                                openReview()
                              }
                            }
                          : undefined
                      }
                      tabIndex={canReview ? 0 : undefined}
                    >
                      <td>
                        <div className="flex items-center gap-2">
                          <Avatar>
                            {submission.student_name
                              .split(' ')
                              .map((word) => word[0])
                              .join('')}
                          </Avatar>
                          <b className="text-[10px]">
                            {submission.student_name}
                          </b>
                        </div>
                      </td>
                      <td>
                        <Badge tone={statusTone(submission.status)}>
                          {statusLabel(submission.status)}
                        </Badge>
                      </td>
                      <td>{formatDateTime(submission.submitted_at)}</td>
                      <td>{formatScore(submission)}</td>
                      <td>
                        {submission.status === 'not_started' ? (
                          '—'
                        ) : (
                          <>
                            <b>{pastePercent}%</b>
                            <span className="mt-[3px] block text-[8px] text-muted">
                              {submission.paste_count} tempelan ·{' '}
                              {Math.round(submission.typing_cpm)} cpm ·{' '}
                              {submission.tab_leaves}× keluar tab
                            </span>
                          </>
                        )}
                      </td>
                      <td>
                        {submission.status === 'not_started' ? (
                          '—'
                        ) : (
                          <LevelBadge level={level} />
                        )}
                      </td>
                      <td>
                        <button
                          className="border-0 bg-transparent text-[9px] font-bold text-brand disabled:text-[#a9b1ad]"
                          disabled={!canReview}
                          onClick={(event) => {
                            event.stopPropagation()
                            openReview()
                          }}
                          type="button"
                        >
                          Tinjau
                        </button>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}

        {submissionsResource.status === 'ready' ? (
          <div className="flex items-center justify-between gap-3 border-t border-line p-[13px_16px] text-[9px] text-muted max-[760px]:flex-col max-[760px]:items-stretch">
            <span>
              Menampilkan {submissions.length} dari {total} siswa
            </span>
            <div className="flex items-center gap-2">
              <Button
                disabled={page <= 1}
                onClick={() => setPage((value) => Math.max(1, value - 1))}
                variant="secondary"
              >
                Sebelumnya
              </Button>
              <span className="self-center">
                Halaman {page} dari {totalPages}
              </span>
              <Button
                disabled={page >= totalPages}
                onClick={() => setPage((value) => value + 1)}
                variant="secondary"
              >
                Berikutnya
              </Button>
            </div>
          </div>
        ) : null}

        <footer className="border-t border-line p-[13px_16px]">
          <IndicatorNote compact>
            <Icon name="info" size={16} />
            <span>
              Indikator berasal dari aktivitas yang tercatat; bukan bukti
              pelanggaran akademik.
            </span>
          </IndicatorNote>
        </footer>
      </section>
      {similaritiesOpen && id ? (
        <SimilarityPairsModal
          assignmentId={id}
          onClose={() => setSimilaritiesOpen(false)}
        />
      ) : null}
    </Page>
  )
}

function similarityTone(level: string) {
  if (level === 'tinggi') return 'pink'
  if (level === 'sedang') return 'amber'
  if (level === 'rendah') return 'green'
  return 'neutral'
}

function SimilarityPairsModal({
  assignmentId,
  onClose,
}: {
  assignmentId: number
  onClose: () => void
}) {
  const go = useGo()
  const [items, setItems] = useState<TeacherSimilarityItem[]>([])
  const [status, setStatus] = useState<'loading' | 'ready' | 'error'>('loading')
  const [error, setError] = useState('')
  const [retry, setRetry] = useState(0)
  const [openingResult, setOpeningResult] = useState<number | null>(null)
  const [openError, setOpenError] = useState('')

  useEffect(() => {
    const controller = new AbortController()
    void listAllTeacherSimilarities(assignmentId, controller.signal)
      .then((result) => {
        if (controller.signal.aborted) return
        setItems(result)
        setStatus('ready')
      })
      .catch((requestError: unknown) => {
        if (controller.signal.aborted) return
        setError(errorMessage(requestError))
        setStatus('error')
      })
    return () => controller.abort()
  }, [assignmentId, retry])

  const openReview = async (item: TeacherSimilarityItem) => {
    setOpeningResult(item.result_id)
    setOpenError('')
    try {
      const controller = new AbortController()
      const submissionId = await findTeacherSubmissionId(
        assignmentId,
        item.student_a.id,
        controller.signal,
      )
      if (submissionId == null) {
        setOpenError('Pengerjaan siswa tidak ditemukan untuk ditinjau.')
        return
      }
      const query = new URLSearchParams({
        compare: String(item.answer_id_b),
      })
      go(`${paths.teacher.review(submissionId)}?${query}`)
    } catch (requestError) {
      setOpenError(errorMessage(requestError))
    } finally {
      setOpeningResult(null)
    }
  }

  return (
    <Modal onClose={openingResult === null ? onClose : undefined} variant="wide">
      <header className="mb-4 flex items-start justify-between gap-3">
        <div>
          <h2 className="m-0 font-heading text-[18px]">Pasangan jawaban mirip</h2>
          <p className="mb-0 mt-1 text-[9px] text-muted">
            Hasil perhitungan dari jawaban yang dikumpulkan untuk tugas ini.
          </p>
        </div>
        <button
          aria-label="Tutup daftar kemiripan"
          className="border-0 bg-transparent disabled:opacity-45"
          disabled={openingResult !== null}
          onClick={onClose}
          type="button"
        >
          <Icon name="close" />
        </button>
      </header>

      {status === 'loading' ? (
        <LoadingState>Memuat pasangan kemiripan...</LoadingState>
      ) : status === 'error' ? (
        <ErrorState
          action={
            <Button
              onClick={() => {
                setStatus('loading')
                setError('')
                setRetry((value) => value + 1)
              }}
              variant="secondary"
            >
              Coba lagi
            </Button>
          }
          title="Daftar kemiripan gagal dimuat."
        >
          {error}
        </ErrorState>
      ) : items.length === 0 ? (
        <div className="py-8 text-center text-[10px] text-muted">
          Tidak ada pasangan di atas ambang.
        </div>
      ) : (
        <div className="max-h-[65vh] overflow-auto rounded-lg border border-line">
          <table>
            <thead>
              <tr>
                <th>Pasangan</th>
                <th>Soal</th>
                <th>Skor</th>
                <th>Level</th>
                <th>Tinjau</th>
              </tr>
            </thead>
            <tbody>
              {items.map((item) => (
                <tr key={item.result_id}>
                  <td>
                    <b>{item.student_a.name}</b>
                    <span className="mx-1 text-muted">—</span>
                    <b>{item.student_b.name}</b>
                    {item.paste_identical ? (
                      <span className="mt-1 block">
                        <Badge tone="pink">Tempelan identik</Badge>
                      </span>
                    ) : null}
                  </td>
                  <td className="max-w-[320px]">{item.question_prompt}</td>
                  <td>{Math.round(item.score * 100)}%</td>
                  <td>
                    <Badge tone={similarityTone(item.level)}>
                      {item.level}
                    </Badge>
                  </td>
                  <td>
                    <Button
                      disabled={openingResult !== null}
                      onClick={() => void openReview(item)}
                      variant="secondary"
                    >
                      {openingResult === item.result_id
                        ? 'Membuka...'
                        : 'Buka tinjau'}
                    </Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {openError ? (
        <div
          className="mt-3 rounded-lg bg-[#fbf0f1] p-3 text-[9px] text-[#8b4f5c]"
          role="alert"
        >
          {openError}
        </div>
      ) : null}
    </Modal>
  )
}
