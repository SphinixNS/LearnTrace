import { useState } from 'react'
import { tasks } from '../../app/data'
import { studentTaskTarget } from '../../app/taskTarget'
import { statusTone } from '../../app/statusTone'
import type { Status } from '../../app/types'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Page, PageHeader } from '../../components/app/Page'
import { EmptyState } from '../../components/app/states'
import { TaskSymbol } from '../../components/app/TaskSymbol'

const filters = [
  'Semua',
  'Belum Mulai',
  'Sedang Dikerjakan',
  'Sudah Submit',
  'Sudah Dinilai',
  'Ditutup',
] as const

function actionLabel(status: Status) {
  if (status === 'Sudah Dinilai') return 'Lihat hasil'
  if (status === 'Belum Mulai' || status === 'Sudah Submit' || status === 'Ditutup')
    return 'Lihat detail'
  return 'Lanjutkan'
}

export function StudentTasksPage() {
  const go = useGo()
  const [filter, setFilter] = useState<Status | 'Semua'>('Semua')
  const [subject, setSubject] = useState('Semua Mapel')
  const [query, setQuery] = useState('')

  const visible = tasks.filter(
    (task) =>
      (filter === 'Semua' || task.status === filter) &&
      (subject === 'Semua Mapel' || task.subject.endsWith(subject)) &&
      task.title.toLowerCase().includes(query.toLowerCase()),
  )

  return (
    <Page>
      <PageHeader
        copy="Temukan tugas dan lanjutkan dari tempat terakhir kamu bekerja."
        eyebrow="PEMBELAJARAN"
        title="Tugas Saya"
      />

      <div className="mb-[22px] flex items-center justify-between gap-[18px] max-[760px]:flex-col max-[760px]:items-stretch">
        <label className="flex w-full max-w-[280px] items-center gap-2 rounded-lg border border-line bg-surface px-[11px] text-muted max-[760px]:max-w-none">
          <Icon name="search" size={18} />
          <input
            className="h-[38px] w-full border-0 bg-transparent text-[11px] outline-none"
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Cari tugas..."
            value={query}
          />
        </label>
        <select
          className="h-[40px] rounded-lg border border-line bg-surface px-[10px] text-[10px] text-ink max-[760px]:w-full"
          onChange={(event) => setSubject(event.target.value)}
          value={subject}
        >
          <option>Semua Mapel</option>
          <option>Pemrograman Dasar</option>
          <option>Basis Data</option>
        </select>
        <div className="flex items-center gap-1 overflow-x-auto max-[760px]:order-2 max-[760px]:w-full">
          {filters.map((item) => (
            <button
              className={
                filter === item
                  ? 'whitespace-nowrap rounded-[7px] border-0 bg-brand-soft px-[12px] py-[9px] text-[10px] font-bold text-brand'
                  : 'whitespace-nowrap rounded-[7px] border-0 bg-transparent px-[12px] py-[9px] text-[10px] font-bold text-muted'
              }
              key={item}
              onClick={() => setFilter(item)}
              type="button"
            >
              {item}
            </button>
          ))}
        </div>
      </div>

      <div className="grid grid-cols-3 gap-[14px] max-[1080px]:grid-cols-2 max-[760px]:grid-cols-1">
        {visible.map((task) => (
          <article
            className="flex min-h-[280px] flex-col rounded-[12px] border border-line bg-surface p-5"
            key={task.id}
          >
            <div className="mb-[22px] flex items-start justify-between">
              <TaskSymbol>PD</TaskSymbol>
              <Badge tone={statusTone(task.status)}>{task.status}</Badge>
            </div>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              {task.subject}
            </span>
            <h2 className="mb-4 mt-[5px] min-h-[45px] font-heading text-[16px] leading-[1.4]">
              {task.title}
            </h2>
            <div className="mb-[17px] flex gap-4 border-y border-line py-3">
              <span className="flex items-center gap-[5px] text-[9px] text-muted">
                <Icon name="clock" size={15} /> {task.deadline}
              </span>
              <span className="flex items-center gap-[5px] text-[9px] text-muted">
                <Icon name="task" size={15} /> {task.questions} soal
              </span>
            </div>
            <Button
              className="mt-auto w-full"
              onClick={() =>
                go(studentTaskTarget(task.status, task.id, task.submissionId))
              }
              variant="secondary"
            >
              {actionLabel(task.status)}
              <Icon name="arrow" size={16} />
            </Button>
          </article>
        ))}
      </div>

      {!visible.length && (
        <EmptyState
          description="Ubah kata pencarian, mapel, atau status yang dipilih."
          title="Tidak ada tugas pada filter ini"
        />
      )}
    </Page>
  )
}
