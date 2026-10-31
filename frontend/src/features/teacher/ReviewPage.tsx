import { useParams } from 'react-router-dom'
import { parseRecordId, paths } from '../../app/paths'
import type { IndicatorLevel } from '../../app/types'
import { useGo } from '../../app/useGo'
import { Badge, LevelBadge } from '../../components/app/Badge'
import { Icon } from '../../components/app/Icon'
import { IndicatorNote } from '../../components/app/IndicatorNote'
import { BackLink } from '../../components/app/links'
import { ContentCard, Page } from '../../components/app/Page'
import { EmptyState, ResourceState } from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type { TeacherSubmissionDetail } from '../../lib/types'
import { useResource } from '../../lib/useResource'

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
  return Number.isNaN(date.getTime())
    ? 'Belum dikumpulkan'
    : new Intl.DateTimeFormat('id-ID', {
        dateStyle: 'medium',
        timeStyle: 'short',
      }).format(date)
}

export function ReviewPage() {
  const { submissionId } = useParams()
  const id = parseRecordId(submissionId)
  const go = useGo()
  const resource = useResource<TeacherSubmissionDetail>(
    id ? endpoints.teacher.submission(id) : null,
  )

  if (resource.status !== 'ready') {
    return <ResourceState emptyTitle="Detail pengerjaan kosong" resource={resource} />
  }

  const submission = resource.data

  return (
    <Page className="max-w-[1200px]">
      <BackLink
        onClick={() =>
          go(paths.teacher.monitoring(submission.assignment_id))
        }
      >
        Kembali ke Monitoring
      </BackLink>

      <div className="mb-[22px] flex items-end justify-between gap-5 max-[760px]:flex-col max-[760px]:items-start">
        <div>
          <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
            TINJAU JAWABAN
          </span>
          <h1 className="mb-1 mt-0 font-heading text-[29px] tracking-[-0.04em]">
            {submission.student.name}
          </h1>
          <p className="m-0 text-[11px] text-muted">
            {submission.assignment.title} · {submission.assignment.class_name}
          </p>
        </div>
        <div className="flex items-center gap-[9px]">
          <Badge
            tone={submission.status === 'graded' ? 'green' : 'blue'}
          >
            {submission.status === 'graded' ? 'Sudah Dinilai' : 'Sudah Submit'}
          </Badge>
          <span className="text-[9px] text-muted">
            Dikumpulkan {formatDate(submission.submitted_at)}
          </span>
          <LevelBadge level={levelLabel(submission.level)} />
        </div>
      </div>

      <IndicatorNote compact>
        <Icon name="info" size={15} />
        <span>
          Indikator berasal dari aktivitas yang tercatat. Bukan bukti
          pelanggaran; keputusan ada pada guru.
        </span>
      </IndicatorNote>

      <section className="my-4 grid grid-cols-4 gap-3 max-[760px]:grid-cols-2">
        {[
          ['Rasio teks ditempel', `${Math.round(submission.metrics.paste_ratio * 100)}%`],
          ['Jumlah tempelan', String(submission.metrics.paste_count)],
          ['Kecepatan mengetik', `${submission.metrics.typing_cpm} karakter/menit`],
          ['Keluar tab', `${submission.metrics.tab_leaves} kali`],
        ].map(([label, value]) => (
          <article
            className="rounded-[10px] border border-line bg-surface p-4"
            key={label}
          >
            <span className="block text-[9px] text-muted">{label}</span>
            <b className="mt-1 block font-heading text-[17px]">{value}</b>
          </article>
        ))}
      </section>

      <ContentCard>
        <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
          JAWABAN SISWA
        </span>
        <h2 className="mb-3 mt-1 font-heading text-[18px]">
          {submission.answers.length} jawaban
        </h2>
        {submission.answers.length ? submission.answers.map((answer, index) => (
          <article
            className="border-t border-line py-4 last:pb-0"
            key={answer.answer_id}
          >
            <div className="mb-2 flex items-center gap-2">
              <span className="font-heading text-[9px] font-extrabold tracking-[0.12em] text-brand">
                SOAL {index + 1}
              </span>
              <Badge tone="blue">{questionType(answer.type)}</Badge>
              <b className="ml-auto text-[9px] text-muted">
                {answer.weight} poin
              </b>
            </div>
            <h3 className="mb-3 mt-1 font-heading text-[14px] leading-[1.5]">
              {answer.prompt}
            </h3>
            <div className="whitespace-pre-wrap rounded-lg bg-[#f7f9f8] p-4 text-[11px] leading-[1.7]">
              {answer.content || 'Tidak ada jawaban.'}
            </div>
            {answer.feedback && (
              <p className="mb-0 mt-3 text-[10px] text-muted">
                Feedback: {answer.feedback}
              </p>
            )}
          </article>
        )) : (
          <EmptyState
            description="Pengerjaan ini belum memiliki jawaban."
            title="Tidak ada jawaban"
          />
        )}
      </ContentCard>
    </Page>
  )
}
