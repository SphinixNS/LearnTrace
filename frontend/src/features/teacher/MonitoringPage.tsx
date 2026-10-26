import { useState } from 'react'
import { assignmentTitle, downloadCsv, indicatorNote } from '../../app/data'
import { overallLevel, similarityLevel } from '../../app/levels'
import { paths } from '../../app/paths'
import type { IndicatorLevel, Status } from '../../app/types'
import { useGo } from '../../app/useGo'
import { Avatar } from '../../components/app/Avatar'
import { Badge, LevelBadge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { IndicatorNote } from '../../components/app/IndicatorNote'
import { BackLink } from '../../components/app/links'
import { Modal } from '../../components/app/Modal'
import { Page, PageHeader } from '../../components/app/Page'
import { cn } from '../../lib/cn'

const students: {
  name: string
  status: Status
  pasted: number
  leaves: number
  similarity: number | null
  match: string
}[] = [
  { name: 'Andi Pratama', status: 'Sudah Submit', pasted: 82, leaves: 4, similarity: 86, match: 'Maya Ananda' },
  { name: 'Raka Aditya', status: 'Sudah Submit', pasted: 18, leaves: 1, similarity: 93, match: 'Maya Ananda' },
  { name: 'Siti Nurhaliza', status: 'Sudah Submit', pasted: 12, leaves: 2, similarity: 84, match: 'Dina Maharani' },
  { name: 'Dina Maharani', status: 'Sudah Dinilai', pasted: 45, leaves: 1, similarity: 84, match: 'Siti Nurhaliza' },
  { name: 'Maya Ananda', status: 'Sudah Submit', pasted: 24, leaves: 3, similarity: 93, match: 'Raka Aditya' },
  { name: 'Farhan Akbar', status: 'Sedang Dikerjakan', pasted: 16, leaves: 0, similarity: null, match: '' },
  { name: 'Citra Lestari', status: 'Sudah Dinilai', pasted: 8, leaves: 1, similarity: 64, match: '' },
  { name: 'Rizky Maulana', status: 'Belum Mulai', pasted: 0, leaves: 0, similarity: null, match: '' },
]

function statusToneFor(status: Status) {
  if (status === 'Sudah Submit') return 'green'
  if (status === 'Sedang Dikerjakan') return 'blue'
  if (status === 'Sudah Dinilai') return 'purple'
  return 'neutral'
}

export function MonitoringPage() {
  const go = useGo()
  const [filter, setFilter] = useState<'Semua' | IndicatorLevel>('Semua')
  const [query, setQuery] = useState('')
  const [pairs, setPairs] = useState(false)
  const [toast, setToast] = useState('')

  const visible = students.filter((student) => {
    const level = overallLevel(student.pasted, student.similarity)
    return (
      (filter === 'Semua' || level === filter) &&
      student.name.toLowerCase().includes(query.toLowerCase())
    )
  })

  const initials = (name: string) =>
    name
      .split(' ')
      .map((word) => word[0])
      .join('')

  return (
    <Page>
      <BackLink onClick={() => go(paths.teacher.tasks)}>Kembali ke Tugas</BackLink>

      <PageHeader
        action={
          <Button variant="secondary" onClick={() => setPairs(true)}>
            Lihat pasangan mirip
          </Button>
        }
        copy="Kelas A · Pemrograman Dasar · Deadline 14 Mei, 23:59"
        eyebrow="PEMANTAUAN TUGAS"
        title={assignmentTitle}
      />

      <div className="mb-[17px] grid grid-cols-4 rounded-[11px] bg-dark text-white max-[760px]:grid-cols-2">
        {[
          ['32', 'Total siswa'],
          ['20', 'Sudah submit'],
          ['9', 'Sedang Dikerjakan'],
          ['3', 'Belum mulai'],
        ].map((item, index) => (
          <div
            className={cn(
              'p-[20px_24px]',
              index !== 3 && 'border-r border-[#365b4d]',
              index === 1 && 'max-[760px]:border-r-0',
            )}
            key={item[1]}
          >
            <strong className="block font-heading text-[23px]">{item[0]}</strong>
            <span className="block text-[9px] text-[#abc1b8]">{item[1]}</span>
          </div>
        ))}
      </div>

      <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
        <div className="flex items-center justify-between p-5 max-[760px]:flex-col max-[760px]:items-stretch max-[760px]:gap-3">
          <div>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              STATUS SISWA
            </span>
            <h2 className="m-0 font-heading text-[17px]">Aktivitas pengerjaan</h2>
          </div>
          <div className="flex items-center gap-[13px] max-[760px]:flex-col max-[760px]:items-stretch">
            <div className="flex items-center gap-1 overflow-x-auto">
              {(['Semua', 'Tinggi', 'Sedang', 'Rendah'] as const).map((item) => (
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
            <label className="flex w-full max-w-[280px] items-center gap-2 rounded-lg border border-line bg-surface px-[11px] text-muted max-[760px]:max-w-none">
              <Icon name="search" size={17} />
              <input
                className="h-[38px] w-full border-0 bg-transparent text-[11px] outline-none"
                onChange={(event) => setQuery(event.target.value)}
                placeholder="Cari siswa..."
                value={query}
              />
            </label>
          </div>
        </div>

        <div className="overflow-x-auto">
          <table>
            <thead>
              <tr>
                <th>Siswa</th>
                <th>Status</th>
                <th>Teks Ditempel</th>
                <th>Keluar tab</th>
                <th>Kemiripan Tertinggi</th>
                <th>Indikator</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {visible.map((student) => {
                const level = overallLevel(student.pasted, student.similarity)
                const similarLevel = similarityLevel(student.similarity)
                return (
                  <tr key={student.name}>
                    <td>
                      <div className="flex items-center gap-2">
                        <Avatar>{initials(student.name)}</Avatar>
                        <b className="text-[10px]">{student.name}</b>
                      </div>
                    </td>
                    <td>
                      <Badge tone={statusToneFor(student.status)}>
                        {student.status}
                      </Badge>
                    </td>
                    <td>
                      <span className="font-heading text-[11px] font-bold">
                        {student.status === 'Belum Mulai'
                          ? '—'
                          : `${student.pasted}%`}
                      </span>
                    </td>
                    <td>
                      {student.status === 'Belum Mulai'
                        ? '—'
                        : `${student.leaves} kali`}
                    </td>
                    <td>
                      {similarLevel ? (
                        <div className="flex min-w-[150px] items-center justify-between gap-[9px]">
                          <span>
                            <b className="block text-[11px]">{student.similarity}%</b>
                            <small className="mt-[2px] block text-[8px] text-muted">
                              dengan {student.match}
                            </small>
                          </span>
                          <LevelBadge level={similarLevel} />
                        </div>
                      ) : (
                        '—'
                      )}
                    </td>
                    <td>
                      {student.status === 'Belum Mulai' ? '—' : <LevelBadge level={level} />}
                    </td>
                    <td>
                      <button
                        className="border-0 bg-transparent text-[9px] font-bold text-brand disabled:text-[#a9b1ad]"
                        disabled={student.status === 'Belum Mulai'}
                        onClick={() => go(paths.teacher.review)}
                        type="button"
                      >
                        Tinjau
                      </button>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>

        <footer className="flex items-center justify-between gap-5 border-t border-line p-[13px_16px] max-[760px]:flex-col max-[760px]:items-stretch">
          <IndicatorNote className="flex-1" compact>
            <Icon name="info" size={16} />
            <span>{indicatorNote}</span>
          </IndicatorNote>
          <Button
            variant="secondary"
            onClick={() => {
              downloadCsv(
                'nilai-kelas-a.csv',
                'nama,status,nilai\nAndi Pratama,Sudah Submit,\n',
              )
              setToast('Berkas CSV diunduh')
              window.setTimeout(() => setToast(''), 2200)
            }}
          >
            Ekspor nilai (CSV)
          </Button>
        </footer>
      </section>

      {pairs && (
        <Modal onClose={() => setPairs(false)} variant="wide">
          <header className="mb-[18px] flex items-start justify-between">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                DI ATAS AMBANG SEDANG
              </span>
              <h2 className="m-0 font-heading text-[18px]">Pasangan jawaban mirip</h2>
            </div>
            <button
              className="border-0 bg-transparent"
              onClick={() => setPairs(false)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <div className="my-[10px] mb-[18px] flex flex-col">
            {[
              ['Maya Ananda', 'Raka Aditya', 'Soal 2', '93%', 'Tinggi'],
              ['Dina Maharani', 'Siti Nurhaliza', 'Soal 1', '84%', 'Sedang'],
              ['Andi Pratama', 'Maya Ananda', 'Soal 3', '86%', 'Sedang'],
            ].map((pair) => (
              <article
                className="grid grid-cols-[1fr_auto_auto_auto] items-center gap-3 border-b border-line py-3 max-[760px]:grid-cols-[1fr_auto]"
                key={`${pair[0]}-${pair[1]}`}
              >
                <div>
                  <b className="block text-[10px]">
                    {pair[0]} · {pair[1]}
                  </b>
                  <span className="mt-[2px] block text-[8px] text-muted">{pair[2]}</span>
                </div>
                <strong className="text-[14px]">{pair[3]}</strong>
                <LevelBadge level={pair[4] as IndicatorLevel} />
                <Button
                  className="max-[760px]:col-span-2"
                  onClick={() => go(paths.teacher.review)}
                  variant="secondary"
                >
                  Lihat bagian yang sama
                </Button>
              </article>
            ))}
          </div>
          <IndicatorNote compact>
            <Icon name="info" size={15} />
            <span>{indicatorNote}</span>
          </IndicatorNote>
        </Modal>
      )}

      {toast && (
        <div className="fixed bottom-[22px] left-1/2 z-[100] flex w-max max-w-[calc(100%-28px)] -translate-x-1/2 items-center gap-[9px] rounded-[9px] bg-dark px-[17px] py-[13px] text-[10px] text-white shadow-panel">
          <Icon name="check" size={17} />
          {toast}
        </div>
      )}
    </Page>
  )
}
