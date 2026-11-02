import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Page, PageHeader } from '../../components/app/Page'
import { TaskSymbol } from '../../components/app/TaskSymbol'
import {
  EmptyState,
  ErrorState,
  LoadingState,
} from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type { TeacherClassListResponse } from '../../lib/types'
import { useResource } from '../../lib/useResource'

const coverClasses = ['bg-[#dcebe4]', 'bg-[#e3e9ef]', 'bg-[#ece7f1]']

function initials(name: string) {
  return name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? '')
    .join('')
}

export function ClassesPage() {
  const go = useGo()
  const resource = useResource<TeacherClassListResponse>(
    endpoints.teacher.classes,
  )
  const items = resource.status === 'ready' ? resource.data.items : []

  return (
    <Page>
      <PageHeader
        copy="Kelas tempat Anda mengajar. Data hanya dapat dilihat."
        eyebrow="PENGAJARAN"
        title="Kelas"
      />

      {resource.status === 'loading' ? (
        <LoadingState>Memuat daftar kelas...</LoadingState>
      ) : resource.status === 'error' || resource.status === 'not_found' ? (
        <ErrorState
          action={
            <Button onClick={resource.retry} variant="secondary">
              Coba lagi
            </Button>
          }
          title="Daftar kelas gagal dimuat."
        >
          {resource.status === 'error'
            ? resource.error
            : 'Daftar kelas tidak ditemukan.'}
        </ErrorState>
      ) : items.length ? (
        <div className="grid grid-cols-3 gap-[14px] max-[1080px]:grid-cols-2 max-[760px]:grid-cols-1">
          {items.map((item, index) => (
            <article
              className="overflow-hidden rounded-[12px] border border-line bg-surface"
              key={item.id}
            >
              <div
                className={`relative h-[95px] p-[17px] ${coverClasses[index % 3]}`}
              >
                <span className="font-heading text-[8px] font-extrabold tracking-[0.12em] text-[#5f766c]">
                  {item.subject_name.toUpperCase()}
                </span>
                <TaskSymbol className="absolute bottom-[-23px]">
                  {initials(item.subject_name)}
                </TaskSymbol>
              </div>
              <div className="p-[33px_20px_20px]">
                <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                  {item.subject_name.toUpperCase()}
                </span>
                <h2 className="my-[5px] mb-[3px] font-heading text-[16px]">
                  {item.name}
                </h2>
                <p className="text-[9px] text-muted">Kelas yang Anda ajar</p>
                <div className="my-[17px] flex gap-[28px]">
                  <span className="text-[9px] text-muted">
                    <b className="block font-heading text-[15px] text-ink">
                      {item.student_count}
                    </b>{' '}
                    Siswa
                  </span>
                  <span className="text-[9px] text-muted">
                    <b className="block font-heading text-[15px] text-ink">
                      {item.assignment_count}
                    </b>{' '}
                    Tugas
                  </span>
                </div>
                <Button
                  className="mt-[18px] w-full"
                  onClick={() => go(paths.teacher.classDetail(item.id))}
                  variant="secondary"
                >
                  Lihat Kelas <Icon name="arrow" size={16} />
                </Button>
              </div>
            </article>
          ))}
        </div>
      ) : (
        <EmptyState
          action={
            <Button onClick={resource.retry} variant="secondary">
              Coba lagi
            </Button>
          }
          description="Kelas yang ditautkan oleh Admin akan muncul di sini."
          icon="class"
          title="Belum ada kelas yang Anda ajar"
        />
      )}

      <div className="my-[13px] mb-[17px] flex items-center gap-[7px] rounded-lg border border-[#d5e2db] bg-[#edf4f0] p-[10px_12px] text-[9px] text-[#557165]">
        <Icon name="info" size={16} /> Kelas dan anggota dikelola oleh Admin.
      </div>
    </Page>
  )
}
