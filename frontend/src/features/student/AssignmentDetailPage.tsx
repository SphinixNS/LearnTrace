import { questions } from '../../app/data'
import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { BackLink } from '../../components/app/links'
import { ContentCard, Page } from '../../components/app/Page'

export function AssignmentDetailPage() {
  const go = useGo()

  return (
    <Page>
      <BackLink onClick={() => go(paths.student.tasks)}>
        Kembali ke Tugas Saya
      </BackLink>

      <section className="mb-[18px] flex items-center justify-between rounded-[13px] bg-dark p-[30px] text-white max-[760px]:flex-col max-[760px]:items-start max-[760px]:p-[22px]">
        <div>
          <div className="flex items-center gap-[10px] text-[11px] text-[#b9c9c3]">
            <Badge tone="blue">Sedang Dikerjakan</Badge>
            <span>Kelas A · Pemrograman Dasar</span>
          </div>
          <h1 className="my-3 mb-2 max-w-[700px] font-heading text-[28px] tracking-[-0.04em] max-[760px]:text-[23px]">
            Latihan Struktur Kontrol dan Perulangan
          </h1>
          <p className="m-0 text-[11px] text-[#b9c9c3]">
            Dr. Budi Santoso · 4 soal tertulis
          </p>
        </div>
        <div className="flex min-w-[210px] items-center gap-3 rounded-[10px] border border-[rgba(255,255,255,0.12)] bg-[rgba(255,255,255,0.08)] p-[15px] max-[760px]:w-full">
          <Icon name="clock" />
          <div>
            <span className="block text-[8px] font-extrabold tracking-[0.1em] text-[#aac3b9]">
              DEADLINE
            </span>
            <b className="my-[3px] block text-[12px]">14 Mei, 23:59</b>
            <small className="block text-[9px] text-[#aac3b9]">
              Durasi 45 menit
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
              Jawab setiap soal dengan jelas dan sesuai format yang diminta.
              Kamu dapat berpindah antarsoal selama waktu masih tersedia.
              Jawaban tersimpan otomatis ke server.
            </p>
          </ContentCard>

          <ContentCard>
            <div className="mb-[13px] flex items-end justify-between">
              <div>
                <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                  DAFTAR SOAL
                </span>
                <h2 className="m-0 font-heading text-[18px]">
                  4 soal · Total 100 poin
                </h2>
              </div>
            </div>
            <div>
              {questions.map((question, index) => (
                <article
                  className="flex items-start gap-[14px] border-t border-line py-4 last:pb-0"
                  key={question.prompt}
                >
                  <span className="flex h-[30px] w-[30px] shrink-0 items-center justify-center rounded-[7px] bg-[#f0f4f2] font-heading text-[11px] font-extrabold">
                    {index + 1}
                  </span>
                  <div className="flex-1">
                    <div className="flex items-center justify-between gap-[10px] text-[11px] text-muted">
                      <Badge
                        tone={
                          index === 1 ? 'purple' : index === 2 ? 'amber' : 'blue'
                        }
                      >
                        {question.kind}
                      </Badge>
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
              Pencatatan ini membantu guru memahami proses pembuatan jawaban.
            </p>
            <ul className="mb-0 mt-[18px] list-none p-0">
              {[
                [
                  'clipboard',
                  'Cara teks masuk',
                  'Diketik, ditempel, dan dihapus, termasuk isi teks yang ditempel.',
                ],
                [
                  'clock',
                  'Waktu pengerjaan',
                  'Durasi yang digunakan pada setiap soal.',
                ],
                [
                  'eye',
                  'Perpindahan halaman',
                  'Waktu saat kamu berpindah tab atau jendela.',
                ],
              ].map(([icon, title, copy], index) => (
                <li
                  className={
                    index === 2
                      ? 'flex items-start gap-[10px] border-t border-[#d5e4dc] py-[13px] text-brand'
                      : 'flex items-start gap-[10px] border-t border-[#d5e4dc] py-[13px] pb-0 text-brand'
                  }
                  key={title}
                >
                  <Icon name={icon} size={18} />
                  <span className="text-[9px] leading-[1.5] text-[#61736b]">
                    <b className="mb-[2px] block text-[10px] text-ink">{title}</b>
                    {copy}
                  </span>
                </li>
              ))}
            </ul>
          </section>

          <div className="my-3 flex items-start gap-[10px] rounded-[9px] border border-line bg-surface p-[13px] text-brand">
            <Icon name="check" size={17} />
            <span>
              <b className="block text-[10px]">
                Persetujuan sudah diberikan pada 12 Mei 2026
              </b>
              <small className="mt-[3px] block text-[8px] text-muted">
                Pencatatan berlaku selama tugas ini dikerjakan.
              </small>
            </span>
          </div>

          <Button
            className="w-full"
            onClick={() => go(paths.student.workspace)}
          >
            Lanjutkan <Icon name="arrow" size={16} />
          </Button>

          <div className="mt-[10px] flex items-center justify-center gap-[6px] text-[9px] text-muted">
            <Icon name="clock" size={17} />
            Timer 45 menit berlanjut dari sesi sebelumnya.
          </div>
        </aside>
      </div>
    </Page>
  )
}
