import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { useAuth } from '../../context/auth-context'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Page, PageHeader, SectionHead } from '../../components/app/Page'
import { StatCard } from '../../components/app/StatCard'
import { EmptyState, ErrorState, LoadingState } from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type { StudentDashboardData } from '../../lib/types'
import { useResource } from '../../lib/useResource'

function formatDeadline(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }).format(date)
}

export function StudentDashboardPage() {
  const go = useGo()
  const { user } = useAuth()
  const resource = useResource<StudentDashboardData>(endpoints.student.dashboard)

  return (
    <Page>
      <PageHeader
        action={<Button onClick={() => go(paths.student.tasks)} variant="secondary">Lihat semua tugas <Icon name="arrow" size={16} /></Button>}
        copy="Pantau tugas dan tenggat kelasmu dari satu tempat."
        eyebrow="DASHBOARD SISWA"
        title={`Halo, ${user?.name ?? 'Siswa'}`}
      />
      {resource.status === 'loading' ? <LoadingState>Memuat ringkasan tugas...</LoadingState> : resource.status === 'error' || resource.status === 'not_found' ? (
        <ErrorState action={<Button onClick={resource.retry} variant="secondary">Coba lagi</Button>} title="Dashboard gagal dimuat.">{resource.status === 'error' ? resource.error : 'Ringkasan tugas tidak ditemukan.'}</ErrorState>
      ) : resource.status === 'empty' ? (
        <EmptyState action={<Button onClick={resource.retry} variant="secondary">Coba lagi</Button>} description="Ringkasan tugas belum tersedia." title="Belum ada ringkasan" />
      ) : (
        <>
          <div className="mb-[35px] grid grid-cols-4 gap-3 max-[1080px]:grid-cols-2">
            <StatCard detail="Belum dimulai" icon="task" label="Tugas Aktif" tone="blue" value={String(resource.data.not_started_count)} />
            <StatCard detail="Sedang dikerjakan" icon="clock" label="Sedang Dikerjakan" tone="purple" value={String(resource.data.in_progress_count)} />
            <StatCard detail="Menunggu dinilai" icon="clipboard" label="Sudah Dikumpulkan" tone="amber" value={String(resource.data.submitted_count)} />
            <StatCard detail="Selesai dinilai" icon="check" label="Sudah Dinilai" tone="green" value={String(resource.data.graded_count)} />
          </div>
          <section>
            <SectionHead eyebrow="TENGGAT TERDEKAT" title="Tugas yang perlu diperhatikan" />
            {resource.data.nearest_deadlines.length ? <div className="overflow-hidden rounded-[11px] border border-line bg-surface">
              {resource.data.nearest_deadlines.map((deadline) => <article className="flex items-center gap-[13px] border-b border-line p-[14px_17px] last:border-0" key={deadline.assignment_id}>
                <span className="flex h-[38px] w-[38px] shrink-0 items-center justify-center rounded-[9px] bg-amber-soft text-amber"><Icon name="clock" size={19} /></span>
                <div className="min-w-0 flex-1"><b className="block truncate font-heading text-[12px]">{deadline.title}</b><span className="mt-[3px] block text-[9px] text-muted">{deadline.subject_name}</span></div>
                <time className="whitespace-nowrap text-[9px] text-muted" dateTime={deadline.due_at}>{formatDeadline(deadline.due_at)}</time>
                <Badge tone="blue">Tenggat</Badge>
                <button aria-label={`Buka ${deadline.title}`} className="border-0 bg-transparent p-1 text-brand" onClick={() => go(paths.student.assignment(deadline.assignment_id))} type="button"><Icon name="arrow" size={16} /></button>
              </article>)}
            </div> : <EmptyState description="Tugas dengan tenggat terdekat akan muncul di sini." title="Belum ada tenggat" />}
          </section>
        </>
      )}
    </Page>
  )
}
