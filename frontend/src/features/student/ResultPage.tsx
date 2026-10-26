import { questions } from '../../app/data'
import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { BackLink } from '../../components/app/links'
import { Eyebrow, Page, PageHeader } from '../../components/app/Page'

const scores: [string, string, string][] = [
  ['Essay', '28', 'Penjelasan perbandingan jelas dan contoh penggunaannya tepat.'],
  ['Kode', '27', 'Logika benar dan fungsi ringkas. Nama variabel sudah mudah dipahami.'],
  ['Query', '22', 'Agregasi dan pengurutan benar. Relasi tabel ditulis dengan baik.'],
  ['Jawaban Singkat', '15', 'Jawaban tepat: O(log n).'],
]

export function ResultPage() {
  const go = useGo()

  return (
    <Page>
      <BackLink onClick={() => go(paths.student.tasks)}>
        Kembali ke Tugas Saya
      </BackLink>

      <PageHeader
        copy="Kuis Dasar Pemodelan Data · Dinilai 10 Mei"
        eyebrow="HASIL DAN FEEDBACK"
        title="Hasil tugasmu"
      />

      <section className="mb-[17px] grid grid-cols-[180px_1fr] items-center gap-[35px] rounded-[13px] bg-dark p-[27px] text-white max-[760px]:grid-cols-1 max-[760px]:text-center">
        <div className="border-r border-[#3a5d50] text-center max-[760px]:border-b max-[760px]:border-r-0 max-[760px]:pb-[18px]">
          <Eyebrow light>NILAI AKHIR</Eyebrow>
          <strong className="font-heading text-[52px] tracking-[-0.06em]">92</strong>
          <small className="block text-[12px] text-[#a9bfb6]">/ 100</small>
        </div>
        <div>
          <Badge tone="green">Sudah Dinilai</Badge>
          <h2 className="my-[10px] mb-[5px] font-heading text-[20px]">
            Kerja yang sangat baik, Andi
          </h2>
          <p className="m-0 max-w-[600px] text-[11px] text-[#b7c9c2]">
            Kamu memahami konsep utama dan dapat menerapkannya dalam jawaban
            kode maupun query.
          </p>
        </div>
      </section>

      <div className="grid grid-cols-[1fr_330px] gap-[17px] max-[1080px]:grid-cols-1">
        <section className="mb-[14px] rounded-[11px] border border-line bg-surface p-[23px]">
          <Eyebrow>RINCIAN NILAI</Eyebrow>
          <h2 className="mb-3 mt-1 font-heading text-[18px]">Nilai per soal</h2>
          <div>
            {scores.map((score, index) => (
              <article
                className="grid grid-cols-[auto_1fr_auto] items-center gap-3 border-t border-line py-[15px]"
                key={score[0]}
              >
                <span className="flex h-[29px] w-[29px] items-center justify-center rounded-full bg-[#f0f3f1] font-heading text-[10px] font-extrabold">
                  {index + 1}
                </span>
                <div>
                  <b className="text-[11px]">
                    Soal {index + 1} · {score[0]}
                  </b>
                  <p className="mb-0 mt-[3px] text-[9px] text-muted">{score[2]}</p>
                </div>
                <strong className="font-heading text-[16px] text-brand">
                  {score[1]} <small className="text-[8px] text-muted">/ {questions[index].weight}</small>
                </strong>
              </article>
            ))}
          </div>
        </section>

        <aside className="rounded-[11px] border border-[#cfe1d8] bg-[#edf5f1] p-[23px]">
          <Eyebrow>KOMENTAR GURU</Eyebrow>
          <h2 className="my-[7px] mb-4 font-heading text-[15px]">
            Dr. Budi Santoso
          </h2>
          <p className="font-heading text-[14px] font-medium leading-[1.7]">
            “Jawabanmu menunjukkan pemahaman yang kuat. Pertahankan penjelasan
            yang langsung ke inti seperti ini. Pada query berikutnya, coba
            tambahkan alias tabel secara konsisten agar lebih mudah dibaca.”
          </p>
          <span className="block text-[9px] text-muted">10 Mei, 16:20</span>
        </aside>
      </div>
    </Page>
  )
}
