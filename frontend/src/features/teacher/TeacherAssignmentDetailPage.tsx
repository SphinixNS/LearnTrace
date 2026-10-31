import { useState } from 'react'
import { useParams } from 'react-router-dom'
import { paths } from '../../app/paths'
import { parseRecordId } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { BackLink } from '../../components/app/links'
import { Modal } from '../../components/app/Modal'
import { ContentCard, Page, PageHeader } from '../../components/app/Page'
import { EmptyState, ResourceState } from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type { TeacherAssignmentDetail } from '../../lib/types'
import { useResource } from '../../lib/useResource'

function questionType(type: TeacherAssignmentDetail['questions'][number]['type']) {
  if (type === 'code') return 'Kode'
  if (type === 'query') return 'Query'
  if (type === 'short') return 'Jawaban Singkat'
  return 'Essay'
}

function formatDate(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime())
    ? 'Tidak ditentukan'
    : new Intl.DateTimeFormat('id-ID', {
        dateStyle: 'medium',
        timeStyle: 'short',
      }).format(date)
}

export function TeacherAssignmentDetailPage() {
  const { assignmentId } = useParams()
  const id = parseRecordId(assignmentId)
  const go = useGo()
  const [modal, setModal] = useState<null | 'deadline' | 'close'>(null)
  const [toast, setToast] = useState('')
  const resource = useResource<TeacherAssignmentDetail>(
    id ? endpoints.teacher.assignment(id) : null,
  )

  if (resource.status !== 'ready') {
    return <ResourceState emptyTitle="Detail tugas kosong" resource={resource} />
  }

  const assignment = resource.data

  return (
    <Page>
      <BackLink onClick={() => go(paths.teacher.tasks)}>Kembali ke Tugas</BackLink>

      <PageHeader
        action={
          <Badge
            tone={
              assignment.status === 'published'
                ? 'blue'
                : assignment.status === 'closed'
                  ? 'neutral'
                  : 'amber'
            }
          >
            {assignment.status === 'published'
              ? 'Aktif'
              : assignment.status === 'closed'
                ? 'Ditutup'
                : 'Draf'}
          </Badge>
        }
        copy={`${assignment.class_name} · ${assignment.subject_name} · ${assignment.questions.length} soal`}
        eyebrow="DETAIL TUGAS"
        title={assignment.title}
      />

      <div className="grid grid-cols-[1fr_350px] gap-[18px] max-[1080px]:grid-cols-1">
        <main>
          <ContentCard>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              RINGKASAN
            </span>
            <h2 className="mb-3 mt-1 font-heading text-[18px]">Informasi tugas</h2>
            <div className="my-[15px] grid grid-cols-3 gap-[10px] border-y border-line py-[15px]">
              {[
                ['Deadline', formatDate(assignment.due_at)],
                [
                  'Durasi',
                  assignment.time_limit_minutes
                    ? `${assignment.time_limit_minutes} menit`
                    : 'Tanpa batas waktu',
                ],
                ['Pengumpulan', `${assignment.submissions.length} pengerjaan`],
              ].map(([label, value]) => (
                <span key={label}>
                  <small className="block text-[8px] text-muted">{label}</small>
                  <b className="mt-[3px] block text-[10px]">{value}</b>
                </span>
              ))}
            </div>
            <p className="mb-0 text-[12px] leading-[1.7] text-[#53625b]">
              {assignment.instructions || 'Tidak ada instruksi tambahan.'}
            </p>
          </ContentCard>

          <ContentCard>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              DAFTAR SOAL · BACA SAJA
            </span>
            <h2 className="mb-3 mt-1 font-heading text-[18px]">
              {assignment.questions.length} soal · Total{' '}
              {assignment.questions.reduce(
                (total, question) => total + question.weight,
                0,
              )}{' '}
              poin
            </h2>
            {assignment.questions.length ? (
            <div>
              {assignment.questions.map((question) => (
                <article
                  className="flex items-start gap-[14px] border-t border-line py-4 last:pb-0"
                  key={question.id}
                >
                  <span className="flex h-[30px] w-[30px] shrink-0 items-center justify-center rounded-[7px] bg-[#f0f4f2] font-heading text-[11px] font-extrabold">
                    {question.order_no}
                  </span>
                  <div className="flex-1">
                    <div className="flex items-center justify-between gap-[10px] text-[11px] text-muted">
                      <Badge tone="blue">{questionType(question.type)}</Badge>
                      <b>{question.weight} poin</b>
                    </div>
                    <p className="mb-0 mt-2 text-[11px] leading-[1.55]">
                      {question.prompt}
                    </p>
                  </div>
                </article>
              ))}
            </div>
            ) : (
              <EmptyState
                description="Belum ada soal yang ditambahkan ke tugas ini."
                title="Daftar soal kosong"
              />
            )}
          </ContentCard>
        </main>

        <aside className="flex h-max flex-col gap-2 rounded-[11px] border border-line bg-surface p-[23px]">
          <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
            AKSI TUGAS
          </span>
          <Button
            className="w-full"
            onClick={() => go(paths.teacher.monitoring(assignment.id))}
          >
            Buka Monitoring
          </Button>
          <Button
            className="w-full"
            onClick={() => go(paths.teacher.edit(assignment.id))}
            variant="secondary"
          >
            Edit
          </Button>
          <Button
            className="w-full"
            onClick={() => setModal('deadline')}
            variant="secondary"
          >
            Perpanjang deadline
          </Button>
          <Button
            className="w-full"
            onClick={() => setModal('close')}
            variant="danger"
          >
            Tutup tugas sekarang
          </Button>
          <p className="text-[8px] leading-[1.5] text-muted">
            Soal dan bobot terkunci karena siswa sudah mulai mengerjakan.
          </p>
        </aside>
      </div>

      {modal && (
        <Modal>
          <div className="mb-4 flex h-[42px] w-[42px] items-center justify-center rounded-[9px] bg-brand-soft text-brand">
            <Icon name="clock" />
          </div>
          <h2 className="mb-[6px] mt-0 font-heading text-[22px]">
            {modal === 'deadline' ? 'Perpanjang deadline' : 'Tutup tugas sekarang?'}
          </h2>
          {modal === 'deadline' ? (
            <label className="block text-[10px] font-bold">
              Deadline baru
              <input
                className="mt-[6px] block w-full rounded-lg border border-line p-[11px]"
                defaultValue="2026-05-21T23:59"
                type="datetime-local"
              />
            </label>
          ) : (
            <p className="text-[11px] text-muted">
              Siswa tidak dapat mulai mengerjakan setelah tugas ditutup.
            </p>
          )}
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setModal(null)}>
              Batal
            </Button>
            <Button
              onClick={() => {
                setToast(
                  modal === 'deadline'
                    ? 'Deadline berhasil diperpanjang.'
                    : 'Tugas berhasil ditutup.',
                )
                setModal(null)
              }}
              variant={modal === 'close' ? 'danger' : 'primary'}
            >
              {modal === 'deadline' ? 'Simpan deadline' : 'Tutup tugas'}
            </Button>
          </div>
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
