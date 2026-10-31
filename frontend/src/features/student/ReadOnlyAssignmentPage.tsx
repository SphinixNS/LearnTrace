import { useParams } from 'react-router-dom'
import { paths, parseRecordId } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { BackLink } from '../../components/app/links'
import { ContentCard, Page } from '../../components/app/Page'
import { EmptyState, ResourceState } from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type {
  ApiQuestion,
  StudentAssignmentDetail,
  StudentSubmissionDetail,
} from '../../lib/types'
import { useResource } from '../../lib/useResource'

function questionType(type: ApiQuestion['type']) {
  if (type === 'code') return 'Kode'
  if (type === 'query') return 'Query'
  if (type === 'short') return 'Jawaban Singkat'
  return 'Essay'
}

export function ReadOnlyAssignmentPage({
  closed = false,
}: {
  closed?: boolean
}) {
  const { assignmentId } = useParams()
  const id = parseRecordId(assignmentId)
  const go = useGo()
  const assignmentResource = useResource<StudentAssignmentDetail>(
    id ? endpoints.student.assignment(id) : null,
  )
  const submissionId =
    assignmentResource.status === 'ready'
      ? assignmentResource.data.submission_id
      : null
  const submissionResource = useResource<StudentSubmissionDetail>(
    !closed && submissionId
      ? endpoints.student.submission(submissionId)
      : null,
  )

  if (assignmentResource.status !== 'ready') {
    return <ResourceState emptyTitle="Detail tugas kosong" resource={assignmentResource} />
  }

  const assignment = assignmentResource.data
  if (!closed && !submissionId) {
    return (
      <Page>
        <EmptyState
          description="Tugas ini belum memiliki data pengumpulan."
          title="Pengumpulan tidak ditemukan"
        />
      </Page>
    )
  }
  if (!closed && submissionResource.status !== 'ready') {
    return (
      <ResourceState
        emptyTitle="Data pengumpulan kosong"
        resource={submissionResource}
      />
    )
  }

  const submission =
    !closed && submissionResource.status === 'ready'
      ? submissionResource.data
      : null
  const answers = submission?.answers ?? []

  return (
    <Page>
      <BackLink onClick={() => go(paths.student.tasks)}>
        Kembali ke Tugas Saya
      </BackLink>

      <section className="mb-[18px] flex items-center justify-between rounded-[13px] bg-dark p-[30px] text-white max-[760px]:flex-col max-[760px]:items-start max-[760px]:p-[22px]">
        <div>
          <div className="flex items-center gap-[10px] text-[11px] text-[#b9c9c3]">
            <Badge tone={closed ? 'neutral' : 'purple'}>
              {closed ? 'Ditutup' : 'Sudah Submit'}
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
          <div>
            <span className="block text-[8px] font-extrabold tracking-[0.1em] text-[#aac3b9]">
              {closed ? 'DEADLINE' : 'STATUS'}
            </span>
            <b className="my-[3px] block text-[12px]">
              {closed ? assignment.due_at : submission?.status}
            </b>
          </div>
        </div>
      </section>

      {closed && (
        <div className="mb-[14px] flex items-center gap-[7px] rounded-[7px] bg-amber-soft p-[10px] text-[9px] text-amber">
          Tugas ini telah ditutup dan hanya dapat dibaca.
        </div>
      )}

      <ContentCard>
        <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
          DAFTAR SOAL · BACA SAJA
        </span>
        <h2 className="mb-3 mt-1 font-heading text-[18px]">
          {assignment.questions.length} soal
        </h2>
        {assignment.questions.length ? assignment.questions.map((question) => {
          const answer = answers.find(
            (item) => item.question_id === question.id,
          )
          return (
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
                <p className="mb-2 mt-2 text-[11px] leading-[1.55]">
                  {question.prompt}
                </p>
                {!closed && (
                  <p className="whitespace-pre-wrap rounded-lg bg-[#f7f9f8] p-3 text-[11px] leading-[1.6]">
                    {answer?.content || 'Tidak ada jawaban.'}
                  </p>
                )}
              </div>
            </article>
          )
        }) : (
          <EmptyState
            description="Belum ada soal yang ditambahkan ke tugas ini."
            title="Daftar soal kosong"
          />
        )}
      </ContentCard>
    </Page>
  )
}
