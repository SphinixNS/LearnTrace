import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { useAuth } from '../../context/auth-context'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Page, PageHeader, SectionHead } from '../../components/app/Page'
import { StatCard } from '../../components/app/StatCard'
import {
  EmptyState,
  ErrorState,
  LoadingState,
  MiniEmpty,
} from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type { TeacherDashboardData } from '../../lib/types'
import { useResource } from '../../lib/useResource'

function formatDeadline(value: string) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  }).format(date)
}

export function TeacherDashboardPage() {
  const go = useGo()
  const { user } = useAuth()
  const resource = useResource<TeacherDashboardData>(endpoints.teacher.dashboard)

  return (
    <Page>
      <PageHeader
        action={
          <Button onClick={() => go(paths.teacher.create)}>
            <Icon name="plus" size={17} /> Buat Tugas
          </Button>
        }
        copy="Pantau tugas tertulis dan selesaikan penilaian dari satu tempat."
        eyebrow="DASHBOARD GURU"
        title={`Halo, ${user?.name ?? 'Guru'}`}
      />

      {resource.status === 'loading' ? (
        <LoadingState>Memuat ringkasan guru...</LoadingState>
      ) : resource.status === 'error' || resource.status === 'not_found' ? (
        <ErrorState
          action={
            <Button onClick={resource.retry} variant="secondary">
              Coba lagi
            </Button>
          }
          title="Dashboard gagal dimuat."
        >
          {resource.status === 'error'
            ? resource.error
            : 'Ringkasan dashboard tidak ditemukan.'}
        </ErrorState>
      ) : resource.status === 'empty' ? (
        <EmptyState
          action={
            <Button onClick={resource.retry} variant="secondary">
              Coba lagi
            </Button>
          }
          description="Belum ada ringkasan tugas untuk ditampilkan."
          title="Ringkasan belum tersedia"
        />
      ) : (
        <>
          <div className="mb-[35px] grid grid-cols-5 gap-3 max-[1080px]:grid-cols-3 max-[760px]:grid-cols-2">
            <StatCard
              detail="Kelas yang Anda ajar"
              icon="class"
              label="Kelas Aktif"
              tone="blue"
              value={String(resource.data.class_count)}
            />
            <StatCard
              detail="Seluruh tugas di kelas Anda"
              icon="task"
              label="Tugas"
              tone="purple"
              value={String(resource.data.assignment_count)}
            />
            <StatCard
              detail="Sudah dikumpulkan siswa"
              icon="clipboard"
              label="Sudah Submit"
              tone="green"
              value={String(resource.data.submitted_count)}
            />
            <StatCard
              detail="Sudah selesai dinilai"
              icon="check"
              label="Sudah Dinilai"
              tone="blue"
              value={String(resource.data.graded_count)}
            />
            <StatCard
              detail="Menunggu penilaian guru"
              icon="eye"
              label="Perlu Dinilai"
              tone="amber"
              value={String(resource.data.pending_review_count)}
            />
          </div>

          <section>
            <SectionHead
              eyebrow="TENGGAT TERDEKAT"
              title="Tugas yang perlu diperhatikan"
            />
            {resource.data.nearest_deadlines.length ? (
              <div className="overflow-hidden rounded-[11px] border border-line bg-surface">
                {resource.data.nearest_deadlines.map((deadline) => (
                  <article
                    className="flex items-center gap-[13px] border-b border-line p-[14px_17px] last:border-0"
                    key={deadline.assignment_id}
                  >
                    <span className="flex h-[38px] w-[38px] shrink-0 items-center justify-center rounded-[9px] bg-amber-soft text-amber">
                      <Icon name="clock" size={19} />
                    </span>
                    <div className="min-w-0 flex-1">
                      <b className="block truncate font-heading text-[12px]">
                        {deadline.title}
                      </b>
                      <span className="mt-[3px] block text-[9px] text-muted">
                        {deadline.class_name}
                      </span>
                    </div>
                    <time
                      className="whitespace-nowrap text-[9px] text-muted"
                      dateTime={deadline.due_at}
                    >
                      {formatDeadline(deadline.due_at)}
                    </time>
                    <button
                      aria-label={`Buka ${deadline.title}`}
                      className="border-0 bg-transparent p-1 text-brand"
                      onClick={() =>
                        go(paths.teacher.taskDetail(deadline.assignment_id))
                      }
                      type="button"
                    >
                      <Icon name="arrow" size={16} />
                    </button>
                  </article>
                ))}
              </div>
            ) : (
              <MiniEmpty icon="clock">
                Belum ada tugas terbit dengan tenggat terdekat.
              </MiniEmpty>
            )}
          </section>
        </>
      )}
    </Page>
  )
}
