import { useState } from 'react'
import { assignmentTitle } from '../../app/data'
import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Modal } from '../../components/app/Modal'
import { Page, PageHeader } from '../../components/app/Page'
import { EmptyState } from '../../components/app/states'
import { TaskSymbol } from '../../components/app/TaskSymbol'

const activeTasks = [
  [1, assignmentTitle, 'Kelas A · Pemrograman Dasar', '14 Mei, 23:59', '20', '12'],
  [2, 'Latihan Percabangan dan Fungsi', 'Kelas B · Pemrograman Dasar', '18 Mei, 20:00', '8', '4'],
  [3, 'Kuis SQL Dasar', 'Kelas A · Pemrograman Dasar', '22 Mei, 23:59', '0', '0'],
]

const completedTasks = [
  [4, 'Kuis Dasar Pemodelan Data', 'Kelas A · Pemrograman Dasar', '8 Mei, 23:59', '32', '0'],
  [5, 'Essay Struktur Data', 'Kelas B · Pemrograman Dasar', '2 Mei, 20:00', '30', '0'],
]

export function TeacherTasksPage() {
  const go = useGo()
  const [tab, setTab] = useState<'Aktif' | 'Draf' | 'Selesai'>('Aktif')
  const [draftDeleted, setDraftDeleted] = useState(false)
  const [confirmDelete, setConfirmDelete] = useState(false)
  const visible = tab === 'Selesai' ? completedTasks : activeTasks

  return (
    <Page>
      <PageHeader
        action={
          <Button onClick={() => go(paths.teacher.create)}>
            <Icon name="plus" size={17} /> Buat tugas
          </Button>
        }
        copy="Kelola tugas tertulis dan lihat status pengumpulan."
        eyebrow="PENGAJARAN"
        title="Tugas"
      />

      <div className="mb-[22px] flex items-center justify-between gap-[18px] max-[760px]:flex-col max-[760px]:items-stretch">
        <div className="flex items-center gap-1 overflow-x-auto max-[760px]:order-2 max-[760px]:w-full">
          {(['Aktif', 'Draf', 'Selesai'] as const).map((item) => (
            <button
              className={
                tab === item
                  ? 'whitespace-nowrap rounded-[7px] border-0 bg-brand-soft px-[12px] py-[9px] text-[10px] font-bold text-brand'
                  : 'whitespace-nowrap rounded-[7px] border-0 bg-transparent px-[12px] py-[9px] text-[10px] font-bold text-muted'
              }
              key={item}
              onClick={() => setTab(item)}
              type="button"
            >
              {item}
            </button>
          ))}
        </div>
        <label className="flex w-full max-w-[280px] items-center gap-2 rounded-lg border border-line bg-surface px-[11px] text-muted max-[760px]:max-w-none">
          <Icon name="search" size={18} />
          <input
            className="h-[38px] w-full border-0 bg-transparent text-[11px] outline-none"
            placeholder="Cari tugas..."
          />
        </label>
      </div>

      {tab === 'Draf' ? (
        draftDeleted ? (
          <EmptyState
            description="Tugas yang disimpan sebelum diterbitkan akan tampil di sini."
            icon="task"
            title="Belum ada tugas draf"
          />
        ) : (
          <div className="grid grid-cols-3 gap-[14px] max-[1080px]:grid-cols-2 max-[760px]:grid-cols-1">
            <article className="flex min-h-[280px] flex-col rounded-[12px] border border-line bg-surface p-5">
              <div className="mb-[22px] flex items-start justify-between">
                <TaskSymbol>PD</TaskSymbol>
                <Badge tone="neutral">Draf</Badge>
              </div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                KELAS B · PEMROGRAMAN DASAR
              </span>
              <h2 className="mb-4 mt-[5px] min-h-[45px] font-heading text-[16px] leading-[1.4]">
                Latihan Rekursi dan Fungsi
              </h2>
              <div className="my-[3px] mb-3 grid grid-cols-2 border-y border-line py-3">
                <span className="text-[9px] text-muted">
                  <b className="block font-heading text-[16px] text-ink">3</b> Soal
                </span>
                <span className="text-[9px] text-muted">
                  <b className="block font-heading text-[16px] text-ink">11 Mei</b>{' '}
                  Terakhir diubah
                </span>
              </div>
              <div className="mt-auto grid gap-[7px]">
                <Button onClick={() => go(paths.teacher.edit(6))}>
                  Lanjutkan edit
                </Button>
                <Button
                  onClick={() => setConfirmDelete(true)}
                  variant="ghost"
                >
                  Hapus draf
                </Button>
              </div>
            </article>
          </div>
        )
      ) : (
        <div className="grid grid-cols-3 gap-[14px] max-[1080px]:grid-cols-2 max-[760px]:grid-cols-1">
          {visible.map((task) => (
            <article
              className="flex min-h-[280px] flex-col rounded-[12px] border border-line bg-surface p-5"
              key={task[0]}
            >
              <div className="mb-[22px] flex items-start justify-between">
                <TaskSymbol>PD</TaskSymbol>
                <Badge tone={tab === 'Selesai' ? 'green' : 'blue'}>
                  {tab === 'Selesai' ? 'Selesai' : 'Aktif'}
                </Badge>
              </div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                {String(task[2]).toUpperCase()}
              </span>
              <h2 className="mb-4 mt-[5px] min-h-[45px] font-heading text-[16px] leading-[1.4]">
                {task[1]}
              </h2>
              <div className="my-[3px] mb-3 grid grid-cols-2 border-y border-line py-3">
                <span className="text-[9px] text-muted">
                  <b className="block font-heading text-[16px] text-ink">
                    {task[4]}
                  </b>{' '}
                  Sudah submit
                </span>
                <span className="text-[9px] text-muted">
                  <b className="block font-heading text-[16px] text-ink">
                    {task[5]}
                  </b>{' '}
                  Perlu dinilai
                </span>
              </div>
              <p className="flex items-center gap-[5px] text-[9px] text-muted">
                <Icon name="clock" size={15} /> {task[3]}
              </p>
              <Button
                className="mt-auto w-full"
                onClick={() => go(paths.teacher.taskDetail(task[0]))}
                variant="secondary"
              >
                Lihat detail <Icon name="arrow" size={16} />
              </Button>
            </article>
          ))}
        </div>
      )}

      {confirmDelete && (
        <Modal>
          <div className="mb-4 flex h-[42px] w-[42px] items-center justify-center rounded-[9px] bg-brand-soft text-brand">
            <Icon name="info" />
          </div>
          <h2 className="mb-[6px] mt-0 font-heading text-[22px]">Hapus draf?</h2>
          <p className="text-[11px] text-muted">
            Draf Latihan Rekursi dan Fungsi akan dihapus.
          </p>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setConfirmDelete(false)}>
              Batal
            </Button>
            <Button
              onClick={() => {
                setDraftDeleted(true)
                setConfirmDelete(false)
              }}
              variant="danger"
            >
              Hapus draf
            </Button>
          </div>
        </Modal>
      )}
    </Page>
  )
}
