import { useState } from 'react'
import { downloadCsv, initialUsers } from '../../app/data'
import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { BackLink } from '../../components/app/links'
import { Modal } from '../../components/app/Modal'
import { Page, PageHeader } from '../../components/app/Page'
import { ErrorState, LoadingState } from '../../components/app/states'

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
  const go = useGo()
  const [tab, setTab] = useState<'students' | 'subjects'>('students')
  const [modal, setModal] = useState<ModalKind>(null)
  const [validation, setValidation] = useState('')
  const [tableState, setTableState] = useState<'ready' | 'loading' | 'error'>('ready')

  const students = initialUsers.filter(
    (user) => user.role === 'Siswa' && user.classOrSubject === 'Kelas A',
  )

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
        copy="32 siswa · 2 mapel"
        eyebrow="DETAIL KELAS"
        title="Kelas A"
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
        onClick={() => {
          setTableState('loading')
          window.setTimeout(
            () => setTableState(tableState === 'ready' ? 'error' : 'ready'),
            650,
          )
        }}
        type="button"
      >
        <Icon name="arrow" size={14} /> Muat ulang tabel
      </button>

      {tableState === 'loading' ? (
        <section className="flex min-h-[230px] items-center justify-center rounded-[11px] border border-line bg-surface p-6">
          <LoadingState className="max-w-[320px]">Memuat data kelas...</LoadingState>
        </section>
      ) : tableState === 'error' ? (
        <section className="flex min-h-[230px] items-center justify-center rounded-[11px] border border-line bg-surface p-6">
          <ErrorState
            action={
              <Button onClick={() => setTableState('ready')} variant="secondary">
                Coba lagi
              </Button>
            }
            className="w-full max-w-[320px]"
            title="Data kelas gagal dimuat."
          />
        </section>
      ) : tab === 'students' ? (
        <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
          <div className="flex items-center justify-between p-5 max-[760px]:flex-col max-[760px]:items-stretch max-[760px]:gap-3">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                ANGGOTA KELAS
              </span>
              <h2 className="m-0 font-heading text-[17px]">32 siswa</h2>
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
                {students.map((user) => (
                  <tr key={user.email}>
                    <td>
                      <b>{user.name}</b>
                    </td>
                    <td>{user.email}</td>
                    <td>
                      <Badge tone="green">Aktif</Badge>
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
                ))}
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
                <tr>
                  <td>
                    <b>Pemrograman Dasar</b>
                  </td>
                  <td>Dr. Budi Santoso</td>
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
                        className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-[#a9b1ad]"
                        disabled
                        title="Tidak dapat dilepas karena sudah memiliki tugas."
                        type="button"
                      >
                        Lepas mapel
                      </button>
                    </div>
                  </td>
                </tr>
                <tr>
                  <td>
                    <b>Basis Data</b>
                  </td>
                  <td>Siti Rahmawati</td>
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
