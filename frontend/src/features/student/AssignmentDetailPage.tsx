import { useParams } from 'react-router-dom'
import { paths, parseRecordId } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { BackLink } from '../../components/app/links'
import { ContentCard, Page } from '../../components/app/Page'
import { EmptyState, ResourceState } from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type { ApiQuestion, StudentAssignmentDetail } from '../../lib/types'
import { useResource } from '../../lib/useResource'

function questionType(type: ApiQuestion['type']) {
  if (type === 'code') return 'Kode'
  if (type === 'query') return 'Query'
  if (type === 'short') return 'Jawaban Singkat'
  return 'Essay'
}

function formatDate(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime())
    ? 'Tidak ditentukan'
    : new Intl.DateTimeFormat('id-ID', {
        dateStyle: 'long',
        timeStyle: 'short',
      }).format(date)
}

export function AssignmentDetailPage() {
  const { assignmentId } = useParams()
  const id = parseRecordId(assignmentId)
  const go = useGo()
  const resource = useResource<StudentAssignmentDetail>(
    id ? endpoints.student.assignment(id) : null,
  )

  if (resource.status !== 'ready') {
    return <ResourceState emptyTitle="Detail tugas kosong" resource={resource} />
  }

  const assignment = resource.data

  return (
    <Page>
      <BackLink onClick={() => go(paths.student.tasks)}>
        Kembali ke Tugas Saya
      </BackLink>

      <section className="mb-[18px] flex items-center justify-between rounded-[13px] bg-dark p-[30px] text-white max-[760px]:flex-col max-[760px]:items-start max-[760px]:p-[22px]">
        <div>
          <div className="flex items-center gap-[10px] text-[11px] text-[#b9c9c3]">
            <Badge tone="blue">
              {assignment.submission_status === 'in_progress'
                ? 'Sedang Dikerjakan'
                : 'Belum Mulai'}
            </Badge>
            <span>
              {assignment.class_name} · {assignment.subject_name}
            </span>
          </div>
          <h1 className="my-3 mb-2 max-w-[700px] font-heading text-[28px] tracking-[-0.04em] max-[760px]:text-[23px]">
            {assignment.title}
          </h1>
          <p className="m-0 text-[11px] text-[#b9c9c3]">
            {assignment.questions.length} soal tertulis
          </p>
        </div>
        <div className="flex min-w-[210px] items-center gap-3 rounded-[10px] border border-[rgba(255,255,255,0.12)] bg-[rgba(255,255,255,0.08)] p-[15px] max-[760px]:w-full">
          <Icon name="clock" />
          <div>
            <span className="block text-[8px] font-extrabold tracking-[0.1em] text-[#aac3b9]">
              DEADLINE
            </span>
            <b className="my-[3px] block text-[12px]">
              {formatDate(assignment.due_at)}
            </b>
            <small className="block text-[9px] text-[#aac3b9]">
              {assignment.time_limit_minutes
                ? `Durasi ${assignment.time_limit_minutes} menit`
                : 'Tanpa batas waktu'}
            </small>
          </div>
        </div>
      </section>

      <div className="grid grid-cols-[1fr_350px] gap-[18px] max-[1080px]:grid-cols-1">
        <main>
          <ContentCard>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              INSTRUKSI
            </span>
            <h2 className="mb-3 mt-1 font-heading text-[18px]">
              Petunjuk pengerjaan
            </h2>
            <p className="mb-0 text-[12px] leading-[1.7] text-[#53625b]">
              {assignment.instructions || 'Tidak ada instruksi tambahan.'}
            </p>
          </ContentCard>

          <ContentCard>
            <div className="mb-[13px] flex items-end justify-between">
              <div>
                <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                  DAFTAR SOAL
                </span>
                <h2 className="m-0 font-heading text-[18px]">
                  {assignment.questions.length} soal · Total{' '}
                  {assignment.questions.reduce(
                    (total, question) => total + question.weight,
                    0,
                  )}{' '}
                  poin
                </h2>
              </div>
            </div>
            {assignment.questions.length ? (
            <div>
              {assignment.questions.map((question) => (
                <article
                  className="flex items-start gap-[14px] border-t border-line py-4 last:pb-0"
                  key={question.id}
                >
                  <span className="flex h-[30px] w-[30px] shrink-0 items-center justify-center rounded-[7px] bg-[#f0f4f2] font-heading text-[11px] font-extrabold">
                    {question.order_no}
                  </span>
                  <div className="flex-1">
                    <div className="flex items-center justify-between gap-[10px] text-[11px] text-muted">
                      <Badge tone="blue">{questionType(question.type)}</Badge>
                      <b>{question.weight} poin</b>
                    </div>
                    <p className="mb-0 mt-2 text-[11px] leading-[1.55]">
                      {question.prompt}
                    </p>
                  </div>
                </article>
              ))}
            </div>
            ) : (
              <EmptyState
                description="Belum ada soal yang ditambahkan ke tugas ini."
                title="Daftar soal kosong"
              />
            )}
          </ContentCard>
        </main>

        <aside className="max-[1080px]:grid max-[1080px]:grid-cols-2 max-[1080px]:gap-3 max-[760px]:block">
          <section className="rounded-[12px] border border-[#cfe1d8] bg-[#edf5f1] p-[23px] max-[1080px]:row-span-3">
            <span className="mb-[17px] flex h-[40px] w-[40px] items-center justify-center rounded-[9px] bg-brand text-white">
              <Icon name="eye" />
            </span>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              TRANSPARANSI AKTIVITAS
            </span>
            <h2 className="mb-2 mt-[5px] font-heading text-[20px] leading-[1.3]">
              Yang dicatat selama kamu mengerjakan
            </h2>
            <p className="text-[10px] leading-[1.5] text-[#5c7469]">
              {assignment.recording_notice}
            </p>
          </section>

          {assignment.consent_at && (
            <div className="my-3 flex items-start gap-[10px] rounded-[9px] border border-line bg-surface p-[13px] text-brand">
              <Icon name="check" size={17} />
              <span>
                <b className="block text-[10px]">
                  Persetujuan diberikan {formatDate(assignment.consent_at)}
                </b>
                <small className="mt-[3px] block text-[8px] text-muted">
                  Pencatatan berlaku selama tugas ini dikerjakan.
                </small>
              </span>
            </div>
          )}

          <Button
            className="w-full"
            disabled={!assignment.submission_id}
            onClick={() => {
              if (assignment.submission_id) {
                go(paths.student.workspace(assignment.submission_id))
              }
            }}
          >
            {assignment.submission_status === 'in_progress'
              ? 'Lanjutkan'
              : 'Mulai mengerjakan'}{' '}
            <Icon name="arrow" size={16} />
          </Button>
          {!assignment.submission_id && (
            <p className="text-[9px] text-muted">
              Alur memulai tugas belum tersedia.
            </p>
          )}
        </aside>
      </div>
    </Page>
  )
}
