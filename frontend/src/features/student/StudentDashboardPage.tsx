import { paths } from '../../app/paths'
import { studentTaskTarget } from '../../app/taskTarget'
import { statusTone } from '../../app/statusTone'
import { tasks } from '../../app/data'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Page, PageHeader } from '../../components/app/Page'
import { StatCard } from '../../components/app/StatCard'
import { TaskSymbol } from '../../components/app/TaskSymbol'

export function StudentDashboardPage() {
  const go = useGo()
  const activeTask = tasks.find((task) => task.status === 'Sedang Dikerjakan')

  return (
    <Page>
      <PageHeader
        action={
          <Button variant="secondary" onClick={() => go(paths.student.tasks)}>
            Lihat semua tugas <Icon name="arrow" size={16} />
          </Button>
        }
        copy="Kelas A · Lanjutkan pekerjaanmu dan lihat tugas yang perlu diperhatikan."
        eyebrow="SENIN, 12 MEI · KELAS A"
        title="Selamat pagi, Andi"
      />

      <div className="mb-[35px] grid grid-cols-3 gap-3 max-[1080px]:grid-cols-2">
        <StatCard
          detail="1 sedang dikerjakan"
          icon="task"
          label="Tugas Aktif"
          tone="blue"
          value="1"
        />
        <StatCard
          detail="Sudah dikumpulkan"
          icon="clock"
          label="Menunggu Dinilai"
          tone="purple"
          value="1"
        />
        <StatCard
          detail="Semester ini"
          icon="check"
          label="Sudah Dinilai"
          tone="green"
          value="6"
        />
      </div>

      <section className="mt-[32px]">
        <div className="mb-[13px] flex items-end justify-between">
          <div>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              TUGAS AKTIF
            </span>
            <h2 className="m-0 font-heading text-[18px] tracking-[-0.03em]">
              Lanjutkan pekerjaanmu
            </h2>
          </div>
        </div>
        <article className="relative flex items-center gap-[19px] rounded-[13px] bg-dark p-[25px_27px] text-white max-[760px]:flex-wrap max-[760px]:items-start max-[760px]:p-5">
          <TaskSymbol className="bg-[rgba(255,255,255,0.1)] text-[#cae1d7]">
            AB
          </TaskSymbol>
          <div className="flex-1 max-[760px]:min-w-[calc(100%-70px)]">
            <div className="flex items-center gap-[10px] text-[11px] text-[#b9c9c3]">
              <Badge tone="blue">Sedang Dikerjakan</Badge>
              <span>Kelas A · Pemrograman Dasar</span>
            </div>
            <h3 className="mb-[6px] mt-[10px] font-heading text-[19px]">
              {activeTask?.title}
            </h3>
            <p className="m-0 flex items-center gap-[7px] text-[10px] text-[#b9c9c3]">
              <Icon name="clock" size={15} /> Deadline 19 Mei, 20:00
              <span>•</span> 4 soal <span>•</span> Durasi 45 menit
            </p>
          </div>
          <Button
            className="bg-surface text-brand hover:bg-surface max-[760px]:ml-[67px]"
            disabled={!activeTask}
            onClick={() => {
              if (activeTask) go(paths.student.assignment(activeTask.id))
            }}
          >
            Lanjutkan <Icon name="arrow" size={16} />
          </Button>
        </article>
      </section>

      <section className="mt-[32px]">
        <div className="mb-[13px] flex items-end justify-between">
          <div>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              RINGKASAN
            </span>
            <h2 className="m-0 font-heading text-[18px] tracking-[-0.03em]">
              Tugas terbaru
            </h2>
          </div>
          <button
            className="flex items-center gap-1 border-0 bg-transparent text-[10px] font-bold text-brand"
            onClick={() => go(paths.student.tasks)}
            type="button"
          >
            Lihat semua <Icon name="arrow" size={15} />
          </button>
        </div>
        <div className="overflow-hidden rounded-[11px] border border-line bg-surface">
          {tasks.map((task) => (
            <article
              className="grid grid-cols-[auto_1fr_auto_auto_auto] items-center gap-[13px] border-b border-line p-[14px_17px] last:border-0 max-[760px]:grid-cols-[auto_1fr_auto]"
              key={task.id}
            >
              <TaskSymbol small>PD</TaskSymbol>
              <div>
                <h3 className="mb-[3px] font-heading text-[12px]">{task.title}</h3>
                <p className="m-0 text-[9px] text-muted">
                  {task.subject} · {task.questions} soal
                </p>
              </div>
              <span className="text-[9px] text-muted max-[760px]:hidden">
                {task.deadline}
              </span>
              <Badge
                className="max-[760px]:col-start-2 max-[760px]:w-max"
                tone={statusTone(task.status)}
              >
                {task.status}
              </Badge>
              <button
                aria-label={`Buka ${task.title}`}
                className="border-0 bg-transparent text-muted max-[760px]:col-start-3 max-[760px]:row-span-2 max-[760px]:row-start-1"
                onClick={() =>
                  go(
                    studentTaskTarget(
                      task.status,
                      task.id,
                      task.submissionId,
                    ),
                  )
                }
                type="button"
              >
                <Icon name="arrow" />
              </button>
            </article>
          ))}
        </div>
      </section>
    </Page>
  )
}
