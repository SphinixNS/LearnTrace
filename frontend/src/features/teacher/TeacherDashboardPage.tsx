import { assignmentTitle, indicatorNote } from '../../app/data'
import { paths } from '../../app/paths'
import type { IndicatorLevel } from '../../app/types'
import { useGo } from '../../app/useGo'
import { Avatar } from '../../components/app/Avatar'
import { Badge, LevelBadge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { IndicatorNote } from '../../components/app/IndicatorNote'
import { Page, PageHeader } from '../../components/app/Page'
import { StatCard } from '../../components/app/StatCard'
import { TaskSymbol } from '../../components/app/TaskSymbol'

const reviews: [string, string, IndicatorLevel, string][] = [
  ['AP', 'Andi Pratama', 'Tinggi', '82% teks ditempel'],
  ['MA', 'Maya Ananda', 'Tinggi', '93% dengan Raka Aditya'],
  ['RA', 'Raka Aditya', 'Tinggi', '93% dengan Maya Ananda'],
  ['DM', 'Dina Maharani', 'Sedang', '84% dengan Siti Nurhaliza'],
]

export function TeacherDashboardPage() {
  const go = useGo()

  return (
    <Page>
      <PageHeader
        action={
          <Button onClick={() => go(paths.teacher.create)}>
            <Icon name="plus" size={17} /> Buat Tugas
          </Button>
        }
        copy="Pantau tugas tertulis dan selesaikan penilaian dari satu tempat."
        eyebrow="SENIN, 12 MEI"
        title="Selamat pagi, Dr. Budi Santoso"
      />

      <div className="mb-[35px] grid grid-cols-4 gap-3 max-[1080px]:grid-cols-2 max-[760px]:grid-cols-2">
        <StatCard
          detail="Semester ini"
          icon="class"
          label="Kelas Aktif"
          tone="blue"
          value="2"
        />
        <StatCard
          detail="2 berakhir minggu ini"
          icon="task"
          label="Tugas Aktif"
          tone="purple"
          value="3"
        />
        <StatCard
          detail="5 masuk hari ini"
          icon="clipboard"
          label="Perlu Dinilai"
          tone="amber"
          value="12"
        />
        <StatCard
          detail="Perlu pemeriksaan guru"
          icon="eye"
          label="Indikator Tinggi untuk Ditinjau"
          tone="pink"
          value="4"
        />
      </div>

      <div className="grid grid-cols-[1.25fr_0.75fr] gap-[17px] max-[1080px]:grid-cols-1">
        <section>
          <div className="mb-[13px] flex items-end justify-between">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                TUGAS BERJALAN
              </span>
              <h2 className="m-0 font-heading text-[18px] tracking-[-0.03em]">
                Ringkasan pengumpulan
              </h2>
            </div>
            <button
              className="flex items-center gap-1 border-0 bg-transparent text-[10px] font-bold text-brand"
              onClick={() => go(paths.teacher.tasks)}
              type="button"
            >
              Semua tugas <Icon name="arrow" size={15} />
            </button>
          </div>
          <article className="rounded-[11px] border border-line bg-surface p-[21px]">
            <div className="mb-[22px] flex items-start justify-between">
              <TaskSymbol>AB</TaskSymbol>
              <Badge tone="blue">Aktif</Badge>
            </div>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              PEMROGRAMAN DASAR A
            </span>
            <h2 className="my-[6px] font-heading text-[17px]">{assignmentTitle}</h2>
            <p className="flex items-center gap-[5px] text-[9px] text-muted">
              <Icon name="clock" size={15} /> Deadline 14 Mei, 23:59
            </p>
            <div className="my-5 mb-[14px] grid grid-cols-4">
              {[
                ['32', 'Siswa'],
                ['20', 'Sudah submit'],
                ['9', 'Sedang Dikerjakan'],
                ['3', 'Belum mulai'],
              ].map(([value, label], index) => (
                <div
                  className={index === 3 ? '' : 'border-r border-line'}
                  key={label}
                >
                  <strong className="block font-heading text-[18px]">{value}</strong>
                  <span className="block text-[8px] text-muted">{label}</span>
                </div>
              ))}
            </div>
            <div className="mt-[14px] flex items-center justify-between">
              <span className="text-[9px] text-muted">20 jawaban sudah masuk</span>
              <Button
                variant="secondary"
                onClick={() => go(paths.teacher.monitoring)}
              >
                Buka Monitoring
              </Button>
            </div>
          </article>
        </section>

        <section>
          <div className="mb-[13px] flex items-end justify-between">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                PERLU DITINJAU
              </span>
              <h2 className="m-0 font-heading text-[18px] tracking-[-0.03em]">
                Indikator terbaru
              </h2>
            </div>
          </div>
          <div className="rounded-[11px] border border-line bg-surface px-[18px] py-[6px]">
            {reviews.map((student, index) => (
              <article
                className="flex items-center gap-[10px] border-b border-line py-[14px] last:border-0"
                key={student[1]}
              >
                <Avatar>{student[0]}</Avatar>
                <div className="flex-1">
                  <b className="block text-[10px]">{student[1]}</b>
                  <span className="mt-[3px] block text-[8px] text-muted">
                    {student[3]}
                  </span>
                </div>
                <LevelBadge level={student[2]} />
                <button
                  className="border-0 bg-transparent p-1 text-brand"
                  onClick={() =>
                    go(index === 0 ? paths.teacher.review : paths.teacher.monitoring)
                  }
                  type="button"
                >
                  <Icon name="arrow" size={16} />
                </button>
              </article>
            ))}
            <IndicatorNote className="my-[9px] mb-3" compact>
              <Icon name="info" size={15} />
              <span>{indicatorNote}</span>
            </IndicatorNote>
          </div>
        </section>
      </div>
    </Page>
  )
}
