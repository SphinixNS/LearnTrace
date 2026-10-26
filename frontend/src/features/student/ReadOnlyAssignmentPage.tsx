import { assignmentTitle, questions } from '../../app/data'
import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Icon } from '../../components/app/Icon'
import { BackLink } from '../../components/app/links'
import { ContentCard, Page } from '../../components/app/Page'

export function ReadOnlyAssignmentPage({ closed = false }: { closed?: boolean }) {
  const go = useGo()
  const shownQuestions = closed ? questions.slice(0, 3) : questions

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
            <span>Kelas A · Pemrograman Dasar</span>
          </div>
          <h1 className="my-3 mb-2 max-w-[700px] font-heading text-[28px] tracking-[-0.04em] max-[760px]:text-[23px]">
            {closed ? 'Latihan Pseudocode Dasar' : assignmentTitle}
          </h1>
          <p className="m-0 text-[11px] text-[#b9c9c3]">
            Dr. Budi Santoso · {shownQuestions.length} soal tertulis
          </p>
        </div>
        <div className="flex min-w-[210px] items-center gap-3 rounded-[10px] border border-[rgba(255,255,255,0.12)] bg-[rgba(255,255,255,0.08)] p-[15px] max-[760px]:w-full">
          <Icon name={closed ? 'clock' : 'check'} />
          <div>
            <span className="block text-[8px] font-extrabold tracking-[0.1em] text-[#aac3b9]">
              {closed ? 'DEADLINE' : 'DIKUMPULKAN'}
            </span>
            <b className="my-[3px] block text-[12px]">
              {closed ? '5 Mei 2026, 20:00' : '12 Mei 2026, 14:48'}
            </b>
            <small className="block text-[9px] text-[#aac3b9]">
              {closed ? 'Tugas sudah ditutup' : 'Menunggu dinilai'}
            </small>
          </div>
        </div>
      </section>

      {closed && (
        <div className="mb-[14px] flex items-center gap-[7px] rounded-[7px] bg-amber-soft p-[10px] text-[9px] text-amber">
          <Icon name="info" size={18} />
          Deadline sudah lewat. Hubungi guru bila ada kendala.
        </div>
      )}

      <ContentCard>
        <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
          DAFTAR SOAL · BACA SAJA
        </span>
        <h2 className="mb-3 mt-1 font-heading text-[18px]">
          {shownQuestions.length} soal
        </h2>
        <div>
          {shownQuestions.map((question, index) => (
            <article
              className="flex items-start gap-[14px] border-t border-line py-4 last:pb-0"
              key={question.prompt}
            >
              <span className="flex h-[30px] w-[30px] shrink-0 items-center justify-center rounded-[7px] bg-[#f0f4f2] font-heading text-[11px] font-extrabold">
                {index + 1}
              </span>
              <div className="flex-1">
                <div className="flex items-center justify-between gap-[10px] text-[11px] text-muted">
                  <Badge tone="blue">{question.kind}</Badge>
                  <b>{question.weight} poin</b>
                </div>
                <p className="mb-0 mt-2 text-[11px] leading-[1.55]">
                  {question.prompt}
                </p>
              </div>
            </article>
          ))}
        </div>
      </ContentCard>
    </Page>
  )
}
