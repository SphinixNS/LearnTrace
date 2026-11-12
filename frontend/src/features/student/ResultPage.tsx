import { useParams } from 'react-router-dom'
import { paths, parseRecordId } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { BackLink } from '../../components/app/links'
import { Eyebrow, Page, PageHeader } from '../../components/app/Page'
import { EmptyState, ResourceState } from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type { StudentResult, StudentSubmissionDetail } from '../../lib/types'
import { useResource } from '../../lib/useResource'

function questionType(type: StudentResult['answers'][number]['type']) {
  if (type === 'code') return 'Kode'
  if (type === 'query') return 'Query'
  if (type === 'short') return 'Jawaban Singkat'
  return 'Essay'
}

function formatDate(value: string | null) {
  if (!value) return 'Belum dinilai'
  const date = new Date(value)
  return Number.isNaN(date.getTime())
    ? 'Belum dinilai'
    : new Intl.DateTimeFormat('id-ID', {
        dateStyle: 'medium',
        timeStyle: 'short',
      }).format(date)
}

export function ResultPage() {
  const { submissionId } = useParams()
  const id = parseRecordId(submissionId)
  const go = useGo()
  const submissionResource = useResource<StudentSubmissionDetail>(
    id ? endpoints.student.submission(id) : null,
  )
  const resource = useResource<StudentResult>(
    id ? endpoints.student.submissionResult(id) : null,
  )

  if (submissionResource.status !== 'ready') {
    return (
      <ResourceState
        emptyTitle="Detail pengumpulan kosong"
        resource={submissionResource}
      />
    )
  }
  if (resource.status !== 'ready') {
    return <ResourceState emptyTitle="Hasil belum tersedia" resource={resource} />
  }

  const result = resource.data
  const submission = submissionResource.data
  const answers = Array.isArray(result.answers) ? result.answers : []
  const assignmentTitle = submission.assignment?.title || 'Tugas'

  return (
    <Page>
      <BackLink onClick={() => go(paths.student.tasks)}>
        Kembali ke Tugas Saya
      </BackLink>

      <PageHeader
        copy={`${assignmentTitle} · Dinilai ${formatDate(result.graded_at)}`}
        eyebrow="HASIL DAN FEEDBACK"
        title="Hasil tugasmu"
      />

      <section className="mb-[17px] grid grid-cols-[180px_1fr] items-center gap-[35px] rounded-[13px] bg-dark p-[27px] text-white max-[760px]:grid-cols-1 max-[760px]:text-center">
        <div className="border-r border-[#3a5d50] text-center max-[760px]:border-b max-[760px]:border-r-0 max-[760px]:pb-[18px]">
          <Eyebrow light>NILAI AKHIR</Eyebrow>
          <strong className="font-heading text-[52px] tracking-[-0.06em]">
            {result.total_score ?? '—'}
          </strong>
          <small className="block text-[12px] text-[#a9bfb6]">/ 100</small>
        </div>
        <div>
          <Badge tone={result.graded_at ? 'green' : 'amber'}>
            {result.graded_at ? 'Sudah Dinilai' : 'Menunggu dinilai'}
          </Badge>
          <h2 className="my-[10px] mb-[5px] font-heading text-[20px]">
            Ringkasan hasil
          </h2>
          <p className="m-0 max-w-[600px] text-[11px] text-[#b7c9c2]">
            {result.general_feedback || 'Belum ada feedback umum.'}
          </p>
        </div>
      </section>

      <section className="mb-[14px] rounded-[11px] border border-line bg-surface p-[23px]">
        <Eyebrow>RINCIAN NILAI</Eyebrow>
        <h2 className="mb-3 mt-1 font-heading text-[18px]">Nilai per soal</h2>
        {answers.length ? answers.map((answer, index) => (
          <article
            className="grid grid-cols-[auto_1fr_auto] items-center gap-3 border-t border-line py-[15px]"
            key={answer.question_id}
          >
            <span className="flex h-[29px] w-[29px] items-center justify-center rounded-full bg-[#f0f3f1] font-heading text-[10px] font-extrabold">
              {index + 1}
            </span>
            <div>
              <b className="text-[11px]">
                Soal {index + 1} · {questionType(answer.type)}
              </b>
              <p className="mb-0 mt-[3px] text-[9px] text-muted">
                {answer.prompt}
              </p>
              <p className="mb-0 mt-[3px] text-[9px] text-muted">
                {answer.feedback || 'Belum ada feedback untuk soal ini.'}
              </p>
            </div>
            <strong className="font-heading text-[16px] text-brand">
              {answer.score ?? '—'}{' '}
              <small className="text-[8px] text-muted">/ {answer.weight}</small>
            </strong>
          </article>
        )) : (
          <EmptyState
            description="Belum ada rincian nilai untuk ditampilkan."
            title="Rincian nilai kosong"
          />
        )}
      </section>
    </Page>
  )
}
