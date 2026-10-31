import { useState } from 'react'
import { useParams } from 'react-router-dom'
import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { BackLink } from '../../components/app/links'
import { Modal } from '../../components/app/Modal'
import { Page, PageHeader } from '../../components/app/Page'
import { ResourceState } from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import { parseRecordId } from '../../app/paths'
import type { AdminClassDetail } from '../../lib/types'
import { useResource } from '../../lib/useResource'

function downloadCsv(filename: string, content: string) {
  const url = URL.createObjectURL(new Blob([content], { type: 'text/csv' }))
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  link.click()
  URL.revokeObjectURL(url)
}

type ModalKind =
  | null
  | 'student'
  | 'subject'
  | 'move'
  | 'teacher'
  | 'rename'
  | 'csv'
  | 'detach'

export function AdminClassDetailPage() {
  const { classId } = useParams()
  const id = parseRecordId(classId)
  const go = useGo()
  const [tab, setTab] = useState<'students' | 'subjects'>('students')
  const [modal, setModal] = useState<ModalKind>(null)
  const [validation, setValidation] = useState('')
  const resource = useResource<AdminClassDetail>(
    id ? endpoints.admin.class(id) : null,
  )

  if (resource.status !== 'ready') {
    return <ResourceState emptyTitle="Detail kelas kosong" resource={resource} />
  }

  const classroom = resource.data

  return (
    <Page>
      <BackLink onClick={() => go(paths.admin.classes)}>Kembali ke Kelas</BackLink>

      <PageHeader
        action={
          <div className="flex gap-2 max-[760px]:flex-wrap">
            <Button variant="secondary" onClick={() => setModal('rename')}>
              Ubah nama kelas
            </Button>
            <Button disabled variant="danger">
              Hapus kelas
            </Button>
          </div>
        }
        copy={`${classroom.student_count} siswa · ${classroom.subject_count} mapel`}
        eyebrow="DETAIL KELAS"
        title={classroom.name}
      />

      <div className="-mt-[18px] mb-5 text-right text-[8px] text-muted max-[760px]:mt-0 max-[760px]:text-left">
        Kelas tidak dapat dihapus karena masih memiliki siswa dan tugas.
      </div>

      <div className="mb-[13px] flex gap-1 overflow-x-auto border-b border-line">
        <button
          className={
            tab === 'students'
              ? 'whitespace-nowrap rounded-[7px] border-0 bg-brand-soft px-[12px] py-[9px] text-[10px] font-bold text-brand'
              : 'whitespace-nowrap rounded-[7px] border-0 bg-transparent px-[12px] py-[9px] text-[10px] font-bold text-muted'
          }
          onClick={() => setTab('students')}
          type="button"
        >
          Siswa
        </button>
        <button
          className={
            tab === 'subjects'
              ? 'whitespace-nowrap rounded-[7px] border-0 bg-brand-soft px-[12px] py-[9px] text-[10px] font-bold text-brand'
              : 'whitespace-nowrap rounded-[7px] border-0 bg-transparent px-[12px] py-[9px] text-[10px] font-bold text-muted'
          }
          onClick={() => setTab('subjects')}
          type="button"
        >
          Mapel & Guru
        </button>
      </div>

      <button
        className="relative z-[2] ml-auto -mt-[50px] mb-[13px] flex items-center gap-[5px] rounded-[7px] border border-line bg-surface p-[8px_10px] text-[8px] font-bold text-brand"
        onClick={resource.retry}
        type="button"
      >
        <Icon name="arrow" size={14} /> Muat ulang tabel
      </button>

      {tab === 'students' ? (
        <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
          <div className="flex items-center justify-between p-5 max-[760px]:flex-col max-[760px]:items-stretch max-[760px]:gap-3">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                ANGGOTA KELAS
              </span>
              <h2 className="m-0 font-heading text-[17px]">
                {classroom.students.length} siswa
              </h2>
            </div>
            <div className="flex gap-2 max-[760px]:flex-wrap">
              <Button variant="secondary" onClick={() => setModal('csv')}>
                Impor CSV
              </Button>
              <Button onClick={() => setModal('student')}>
                <Icon name="plus" size={15} /> Tambah Siswa
              </Button>
            </div>
          </div>
          <div className="overflow-x-auto">
            <table>
              <thead>
                <tr>
                  <th>Nama</th>
                  <th>Email</th>
                  <th>Status</th>
                  <th>Aksi</th>
                </tr>
              </thead>
              <tbody>
                {classroom.students.length ? classroom.students.map((student) => (
                  <tr key={student.id}>
                    <td>
                      <b>{student.name}</b>
                    </td>
                    <td>{student.email}</td>
                    <td>
                      <Badge tone={student.is_active ? 'green' : 'neutral'}>
                        {student.is_active ? 'Aktif' : 'Nonaktif'}
                      </Badge>
                    </td>
                    <td>
                      <button
                        className="border-0 bg-transparent text-[9px] font-bold text-brand"
                        type="button"
                      >
                        Keluarkan dari kelas
                      </button>
                    </td>
                  </tr>
                )) : (
                  <tr>
                    <td className="py-8 text-center text-muted" colSpan={4}>
                      Belum ada siswa di kelas ini.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </section>
      ) : (
        <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
          <div className="flex items-center justify-between p-5 max-[760px]:flex-col max-[760px]:items-stretch max-[760px]:gap-3">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                MAPEL DI KELAS
              </span>
              <h2 className="m-0 font-heading text-[17px]">Penugasan guru</h2>
            </div>
            <Button onClick={() => setModal('subject')}>
              <Icon name="plus" size={15} /> Tambah Mapel ke Kelas
            </Button>
          </div>
          <div className="overflow-x-auto">
            <table>
              <thead>
                <tr>
                  <th>Mapel</th>
                  <th>Guru</th>
                  <th>Aksi</th>
                </tr>
              </thead>
              <tbody>
                {classroom.subjects.length ? classroom.subjects.map((subject) => (
                  <tr key={subject.class_subject_id}>
                    <td>
                      <b>{subject.subject_name}</b>
                    </td>
                    <td>{subject.teacher_name}</td>
                    <td>
                      <div className="flex items-center gap-[9px]">
                        <button
                          className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-brand"
                          onClick={() => setModal('teacher')}
                          type="button"
                        >
                          Ganti guru
                        </button>
                        <button
                          className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-muted"
                          onClick={() => setModal('detach')}
                          type="button"
                        >
                          Lepas mapel
                        </button>
                      </div>
                    </td>
                  </tr>
                )) : (
                  <tr>
                    <td className="py-8 text-center text-muted" colSpan={3}>
                      Belum ada mapel yang ditautkan ke kelas ini.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </section>
      )}

      {modal === 'student' && (
        <Modal variant="compact">
          <header className="mb-[18px] flex items-start justify-between">
            <h2 className="m-0 font-heading text-[18px]">Tambah Siswa</h2>
            <button
              className="border-0 bg-transparent"
              onClick={() => setModal(null)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <label className="block text-[10px] font-bold">
            Pilih siswa
            <select
              className="mt-[6px] block w-full rounded-lg border border-line p-[10px]"
              onChange={(event) =>
                event.target.value.includes('Kelas B') && setModal('move')
              }
            >
              <option>Rizky Maulana · Belum ada kelas</option>
              <option>Maya Ananda · Kelas B</option>
            </select>
          </label>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setModal(null)}>
              Batal
            </Button>
            <Button onClick={() => setModal(null)}>Tambah</Button>
          </div>
        </Modal>
      )}

      {modal === 'move' && (
        <Modal variant="compact">
          <div className="mb-4 flex h-[42px] w-[42px] items-center justify-center rounded-[9px] bg-brand-soft text-brand">
            <Icon name="info" />
          </div>
          <h2 className="mb-[6px] mt-0 font-heading text-[18px]">
            Pindahkan siswa?
          </h2>
          <p className="text-[10px] leading-[1.5] text-muted">
            Siswa ini sudah memiliki 2 pengumpulan di kelas lama. Riwayat nilai
            tetap tersimpan, tetapi tugas kelas lama tidak lagi tampil di daftar
            tugasnya.
          </p>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setModal(null)}>
              Batal
            </Button>
            <Button onClick={() => setModal(null)}>Pindahkan</Button>
          </div>
        </Modal>
      )}

      {modal === 'subject' && (
        <Modal variant="compact">
          <header className="mb-[18px] flex items-start justify-between">
            <h2 className="m-0 font-heading text-[18px]">Tambah Mapel ke Kelas</h2>
            <button
              className="border-0 bg-transparent"
              onClick={() => setModal(null)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <label className="block text-[10px] font-bold">
            Mapel
            <select
              className="mt-[6px] block w-full rounded-lg border border-line p-[10px]"
              onChange={(event) =>
                event.target.value === 'Pemrograman Dasar' &&
                setValidation('Mapel ini sudah ada di Kelas A.')
              }
            >
              <option>Pilih mapel</option>
              <option>Pemrograman Dasar</option>
              <option>Basis Data</option>
            </select>
          </label>
          <label className="mt-[13px] block text-[10px] font-bold">
            Guru
            <select className="mt-[6px] block w-full rounded-lg border border-line p-[10px]">
              <option>Siti Rahmawati · Basis Data</option>
            </select>
          </label>
          {validation && (
            <div className="mt-[10px] flex items-center gap-[7px] rounded-[7px] border border-[#ecd3d8] bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]">
              {validation} Satu mapel hanya boleh sekali per kelas.
            </div>
          )}
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setModal(null)}>
              Batal
            </Button>
            <Button onClick={() => setModal(null)}>Tambahkan</Button>
          </div>
        </Modal>
      )}

      {modal === 'teacher' && (
        <Modal variant="compact">
          <header className="mb-[18px] flex items-start justify-between">
            <h2 className="m-0 font-heading text-[18px]">Ganti guru</h2>
            <button
              className="border-0 bg-transparent"
              onClick={() => setModal(null)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <p className="text-[10px] leading-[1.5] text-muted">
            Hanya guru yang memegang mapel ini yang dapat dipilih.
          </p>
          <div className="flex items-center gap-[7px] rounded-[7px] bg-amber-soft p-[10px] text-[9px] text-amber">
            Mapel ini sudah memiliki 3 tugas. Guru baru akan mengelola tugas
            tersebut dan guru lama tidak lagi bisa mengaksesnya.
          </div>
          <label className="mt-[13px] block text-[10px] font-bold">
            Guru
            <select className="mt-[6px] block w-full rounded-lg border border-line p-[10px]">
              <option>Dr. Budi Santoso · Pemrograman Dasar</option>
            </select>
          </label>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setModal(null)}>
              Batal
            </Button>
            <Button onClick={() => setModal(null)}>Simpan</Button>
          </div>
        </Modal>
      )}

      {modal === 'rename' && (
        <Modal variant="compact">
          <header className="mb-[18px] flex items-start justify-between">
            <h2 className="m-0 font-heading text-[18px]">Ubah nama kelas</h2>
            <button
              className="border-0 bg-transparent"
              onClick={() => setModal(null)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <label className="block text-[10px] font-bold">
            Nama kelas
            <input
              className="mt-[6px] block w-full rounded-lg border border-line p-[10px]"
              defaultValue="Kelas A"
              onChange={(event) =>
                setValidation(
                  event.target.value === 'Kelas B' ? 'Nama kelas sudah dipakai' : '',
                )
              }
            />
          </label>
          {validation && (
            <div className="mt-[10px] flex items-center gap-[7px] rounded-[7px] border border-[#ecd3d8] bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]">
              {validation}
            </div>
          )}
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setModal(null)}>
              Batal
            </Button>
            <Button
              disabled={Boolean(validation)}
              onClick={() => setModal(null)}
            >
              Simpan
            </Button>
          </div>
        </Modal>
      )}

      {modal === 'csv' && (
        <Modal variant="admin">
          <header className="mb-[18px] flex items-start justify-between">
            <h2 className="m-0 font-heading text-[18px]">
              Impor keanggotaan kelas
            </h2>
            <button
              className="border-0 bg-transparent"
              onClick={() => setModal(null)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <Button
            variant="secondary"
            onClick={() =>
              downloadCsv('templat-keanggotaan-kelas.csv', 'nama,email,kelas\n')
            }
          >
            Unduh templat
          </Button>
          <label className="mt-3 flex min-h-[95px] flex-col items-center justify-center rounded-lg border border-dashed border-[#b5c5bd] p-3 text-brand">
            <Icon name="plus" size={20} />
            <b className="mt-[5px] text-[9px]">Pilih CSV siswa</b>
            <span className="text-[7px] text-muted">Kolom: nama, email, kelas</span>
            <input accept=".csv" className="hidden" type="file" />
          </label>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setModal(null)}>
              Batal
            </Button>
            <Button onClick={() => setModal(null)}>Impor</Button>
          </div>
        </Modal>
      )}

      {modal === 'detach' && (
        <Modal variant="compact">
          <div className="mb-4 flex h-[42px] w-[42px] items-center justify-center rounded-[9px] bg-brand-soft text-brand">
            <Icon name="info" />
          </div>
          <h2 className="mb-[6px] mt-0 font-heading text-[18px]">
            Lepas mapel dari kelas?
          </h2>
          <p className="text-[10px] leading-[1.5] text-muted">
            Basis Data akan dilepas dari Kelas A.
          </p>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setModal(null)}>
              Batal
            </Button>
            <Button onClick={() => setModal(null)} variant="danger">
              Lepas mapel
            </Button>
          </div>
        </Modal>
      )}
    </Page>
  )
}
