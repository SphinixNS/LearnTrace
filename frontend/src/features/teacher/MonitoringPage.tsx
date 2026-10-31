import { useState } from 'react'
import { useParams } from 'react-router-dom'
import { parseRecordId, paths } from '../../app/paths'
import type { IndicatorLevel } from '../../app/types'
import { useGo } from '../../app/useGo'
import { Avatar } from '../../components/app/Avatar'
import { Badge, LevelBadge } from '../../components/app/Badge'
import { Icon } from '../../components/app/Icon'
import { IndicatorNote } from '../../components/app/IndicatorNote'
import { BackLink } from '../../components/app/links'
import { Page, PageHeader } from '../../components/app/Page'
import { EmptyState, ResourceState } from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type {
  AssignmentDetail,
  Paginated,
  TeacherSubmissionRow,
} from '../../lib/types'
import { useResource } from '../../lib/useResource'

type StatusFilter = 'Semua' | 'in_progress' | 'submitted' | 'graded' | 'not_started'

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

function levelLabel(level: string): IndicatorLevel {
  if (level === 'tinggi') return 'Tinggi'
  if (level === 'sedang') return 'Sedang'
  return 'Rendah'
}

export function MonitoringPage() {
  const { assignmentId } = useParams()
  const id = parseRecordId(assignmentId)
  const go = useGo()
  const [filter, setFilter] = useState<StatusFilter>('Semua')
  const [query, setQuery] = useState('')
  const search = new URLSearchParams()
  if (filter !== 'Semua') search.set('status', filter)
  if (query.trim()) search.set('search', query.trim())
  search.set('page', '1')
  search.set('limit', '20')
  const listPath = id
    ? `${endpoints.teacher.assignmentSubmissions(id)}?${search.toString()}`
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
  if (submissionsResource.status !== 'ready') {
    return (
      <ResourceState
        emptyTitle="Belum ada data pengerjaan"
        resource={submissionsResource}
      />
    )
  }

  const assignment = assignmentResource.data
  const submissions = submissionsResource.data.items
  const counts = [
    ['Total siswa', submissionsResource.data.total],
    [
      'Sudah submit',
      submissions.filter((submission) => submission.status === 'submitted')
        .length,
    ],
    [
      'Sedang dikerjakan',
      submissions.filter((submission) => submission.status === 'in_progress')
        .length,
    ],
    [
      'Belum mulai',
      submissions.filter((submission) => submission.status === 'not_started')
        .length,
    ],
  ]

  return (
    <Page>
      <BackLink onClick={() => go(paths.teacher.tasks)}>
        Kembali ke Tugas
      </BackLink>

      <PageHeader
        copy={`${assignment.class_name} · ${assignment.subject_name} · ${new Date(assignment.due_at).toLocaleString('id-ID')}`}
        eyebrow="PEMANTAUAN TUGAS"
        title={assignment.title}
      />

      <div className="mb-[17px] grid grid-cols-4 rounded-[11px] bg-dark text-white max-[760px]:grid-cols-2">
        {counts.map(([label, count], index) => (
          <div
            className={`p-[20px_24px] ${index < 3 ? 'border-r border-[#365b4d]' : ''}`}
            key={label}
          >
            <strong className="block font-heading text-[23px]">{count}</strong>
            <span className="block text-[9px] text-[#abc1b8]">{label}</span>
          </div>
        ))}
      </div>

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
                  onClick={() => setFilter(value)}
                  type="button"
                >
                  {label}
                </button>
              ))}
            </div>
            <label className="flex w-full max-w-[280px] items-center gap-2 rounded-lg border border-line bg-surface px-[11px] text-muted max-[760px]:max-w-none">
              <Icon name="search" size={17} />
              <input
                className="h-[38px] w-full border-0 bg-transparent text-[11px] outline-none"
                onChange={(event) => setQuery(event.target.value)}
                placeholder="Cari siswa..."
                value={query}
              />
            </label>
          </div>
        </div>

        {submissions.length === 0 ? (
          <EmptyState
            description="Belum ada pengerjaan yang sesuai dengan filter ini."
            title="Tidak ada data pengerjaan"
          />
        ) : (
          <div className="overflow-x-auto">
            <table>
              <thead>
                <tr>
                  <th>Siswa</th>
                  <th>Status</th>
                  <th>Teks ditempel</th>
                  <th>Keluar tab</th>
                  <th>Indikator</th>
                  <th />
                </tr>
              </thead>
              <tbody>
                {submissions.map((submission) => {
                  const level = levelLabel(submission.level)
                  const pastePercent = Math.round(submission.paste_ratio * 100)
                  return (
                    <tr key={submission.submission_id}>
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
                      <td>
                        {submission.status === 'not_started'
                          ? '—'
                          : `${pastePercent}%`}
                      </td>
                      <td>
                        {submission.status === 'not_started'
                          ? '—'
                          : `${submission.tab_leaves} kali`}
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
                          disabled={submission.status === 'not_started'}
                          onClick={() =>
                            go(paths.teacher.review(submission.submission_id))
                          }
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
    </Page>
  )
}
