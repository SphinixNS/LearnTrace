import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Icon } from '../../components/app/Icon'
import { ContentCard, Page, PageHeader } from '../../components/app/Page'
import { Button } from '../../components/app/Button'
import { EmptyState, ErrorState, LoadingState } from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type { AdminDashboardData, AdminDashboardWarning } from '../../lib/types'
import { useResource } from '../../lib/useResource'

const warningDestination = (warning: AdminDashboardWarning) => {
  switch (warning.code) {
    case 'STUDENTS_WITHOUT_CLASS': return paths.admin.users
    case 'TEACHERS_WITHOUT_SUBJECT': return paths.admin.users
    case 'CLASSES_WITHOUT_SUBJECT': return paths.admin.classes
    default: return paths.admin.dashboard
  }
}

export function AdminDashboardPage() {
  const go = useGo()
  const resource = useResource<AdminDashboardData>(endpoints.admin.dashboard)

  return (
    <Page>
      <PageHeader copy="Kelola struktur akun, kelas, dan mapel LearnTrace." eyebrow="ADMINISTRASI" title="Dashboard Admin" />
      {resource.status === 'loading' ? <LoadingState>Memuat ringkasan admin...</LoadingState> : resource.status === 'error' ? (
        <ErrorState action={<Button onClick={resource.retry} variant="secondary">Coba lagi</Button>} title="Dashboard gagal dimuat.">{resource.error}</ErrorState>
      ) : resource.status === 'not_found' ? (
        <ErrorState action={<Button onClick={resource.retry} variant="secondary">Coba lagi</Button>} title="Ringkasan dashboard tidak tersedia.">Pastikan API admin dashboard sudah aktif.</ErrorState>
      ) : resource.status === 'empty' ? (
        <EmptyState title="Ringkasan belum tersedia" description="Belum ada data ringkasan untuk ditampilkan." action={<Button onClick={resource.retry} variant="secondary">Coba lagi</Button>} />
      ) : (
        <>
          <div className="mb-[24px] grid grid-cols-5 gap-[10px] max-[1080px]:grid-cols-3 max-[760px]:grid-cols-2">
            {[
              ['total_users', 'Pengguna'],
              ['total_teachers', 'Guru'],
              ['total_students', 'Siswa'],
              ['total_classes', 'Kelas'],
              ['total_subjects', 'Mapel'],
            ].map(([key, label]) => (
              <article className="rounded-[10px] border border-line bg-surface p-[17px]" key={key}>
                <strong className="block font-heading text-[22px]">{resource.data[key as keyof AdminDashboardData] as number}</strong>
                <span className="mt-[3px] block text-[8px] text-muted">{label}</span>
              </article>
            ))}
          </div>
          <div className="grid grid-cols-[1fr_1.2fr] gap-[15px] max-[1080px]:grid-cols-1">
            <ContentCard>
              <div className="mb-[13px]">
                <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">PERLU PERHATIAN</span>
                <h2 className="m-0 font-heading text-[18px] tracking-[-0.03em]">Struktur data</h2>
              </div>
              {resource.data.warnings.length ? resource.data.warnings.map((warning) => (
                <button className="flex w-full items-center gap-[11px] border-0 border-t border-line bg-transparent py-[13px] text-left" key={warning.code} onClick={() => go(warningDestination(warning))} type="button">
                  <span className="flex h-[34px] w-[34px] items-center justify-center rounded-[7px] bg-amber-soft text-amber"><Icon name="info" size={18} /></span>
                  <span className="flex-1"><b className="block text-[10px]">{warning.message}</b><small className="mt-[3px] block text-[8px] text-muted">Buka halaman terkait untuk melengkapi data.</small></span>
                  <Icon name="arrow" size={16} />
                </button>
              )) : <p className="border-t border-line py-4 text-[9px] text-muted">Tidak ada peringatan. Data struktur sudah lengkap.</p>}
            </ContentCard>
            <ContentCard>
              <div className="mb-[13px]">
                <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">AKUN TERBARU</span>
                <h2 className="m-0 font-heading text-[18px] tracking-[-0.03em]">5 akun terbaru</h2>
              </div>
              {resource.data.recent_users.length ? resource.data.recent_users.slice(0, 5).map((user) => (
                <article className="grid grid-cols-[auto_1fr_auto] items-center gap-[10px] border-t border-line py-[10px]" key={user.id}>
                  <span className="h-[7px] w-[7px] rounded-full bg-brand" />
                  <div><b className="block text-[9px]">{user.name}</b><small className="block text-[7px] capitalize text-muted">{user.role}</small></div>
                  <time className="text-[7px] text-muted" dateTime={user.created_at}>{new Date(user.created_at).toLocaleDateString('id-ID')}</time>
                </article>
              )) : <p className="border-t border-line py-4 text-[9px] text-muted">Belum ada akun terbaru.</p>}
            </ContentCard>
          </div>
        </>
      )}
    </Page>
  )
}
