import { useRef, useState } from 'react'
import {
  downloadCsv,
  initialUsers,
  type AdminUser,
} from '../../app/data'
import { Avatar } from '../../components/app/Avatar'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Modal } from '../../components/app/Modal'
import { Page, PageHeader } from '../../components/app/Page'
import { ErrorState, LoadingState } from '../../components/app/states'

type TableState = 'ready' | 'loading' | 'error'

export function AdminUsersPage() {
  const [users, setUsers] = useState(initialUsers)
  const [query, setQuery] = useState('')
  const [roleFilter, setRoleFilter] = useState('Semua')
  const [statusFilter, setStatusFilter] = useState('Semua')
  const [modal, setModal] = useState<
    null | 'add' | 'edit' | 'csv' | 'password' | 'reset-password' | 'csv-result'
  >(null)
  const [selectedUser, setSelectedUser] = useState<AdminUser | null>(null)
  const [pageNumber, setPageNumber] = useState(1)
  const [newRole, setNewRole] = useState<'Siswa' | 'Guru'>('Siswa')
  const [tableState, setTableState] = useState<TableState>('ready')
  const refreshCount = useRef(0)
  const [confirmAction, setConfirmAction] = useState<null | {
    type: 'reset' | 'status'
    name: string
  }>(null)

  const visible = users.filter(
    (user) =>
      user.name.toLowerCase().includes(query.toLowerCase()) &&
      (roleFilter === 'Semua' || user.role === roleFilter) &&
      (statusFilter === 'Semua' || user.status === statusFilter),
  )
  const pagedUsers = visible.slice((pageNumber - 1) * 10, pageNumber * 10)
  const totalPages = Math.max(1, Math.ceil(visible.length / 10))

  const toggleStatus = (name: string) =>
    setUsers((current) =>
      current.map((user) =>
        user.name === name
          ? { ...user, status: user.status === 'Aktif' ? 'Nonaktif' : 'Aktif' }
          : user,
      ),
    )

  const refresh = () => {
    refreshCount.current += 1
    setTableState('loading')
    window.setTimeout(
      () => setTableState(refreshCount.current % 2 === 0 ? 'error' : 'ready'),
      650,
    )
  }

  const fieldClass =
    'mt-[6px] block w-full rounded-lg border border-line bg-surface p-[10px] disabled:bg-[#f2f4f3] disabled:text-muted'

  return (
    <Page>
      <PageHeader
        action={
          <div className="flex gap-2 max-[760px]:flex-wrap">
            <Button variant="secondary" onClick={() => setModal('csv')}>
              Impor CSV
            </Button>
            <Button onClick={() => setModal('add')}>
              <Icon name="plus" size={16} /> Tambah Pengguna
            </Button>
          </div>
        }
        copy="Admin membuat dan mengelola seluruh akun."
        eyebrow="ADMINISTRASI"
        title="Pengguna"
      />

      <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
        <div className="flex items-center gap-[9px] p-[17px] max-[760px]:flex-col max-[760px]:items-stretch">
          <label className="flex w-full items-center gap-2 rounded-lg border border-line bg-surface px-[11px] text-muted">
            <Icon name="search" size={17} />
            <input
              className="h-[30px] w-full border-0 bg-transparent text-[9px] outline-none"
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Cari nama atau email..."
              value={query}
            />
          </label>
          <select
            className="rounded-[7px] border border-line bg-surface p-[9px] text-[9px]"
            onChange={(event) => setRoleFilter(event.target.value)}
          >
            <option>Semua</option>
            <option>Guru</option>
            <option>Siswa</option>
          </select>
          <select
            className="rounded-[7px] border border-line bg-surface p-[9px] text-[9px]"
            onChange={(event) => setStatusFilter(event.target.value)}
          >
            <option>Semua</option>
            <option>Aktif</option>
            <option>Nonaktif</option>
          </select>
          <button
            className="inline-flex items-center gap-[5px] whitespace-nowrap rounded-[7px] border border-line bg-surface p-[8px_10px] text-[8px] font-bold text-brand"
            onClick={refresh}
            type="button"
          >
            <Icon name="arrow" size={14} /> Muat ulang
          </button>
        </div>

        <div className="overflow-x-auto">
          {tableState === 'loading' ? (
            <div className="flex min-h-[230px] items-center justify-center p-6">
              <LoadingState className="max-w-[320px]">Memuat pengguna...</LoadingState>
            </div>
          ) : tableState === 'error' ? (
            <div className="flex min-h-[230px] items-center justify-center p-6">
              <ErrorState
                action={
                  <Button onClick={refresh} variant="secondary">
                    Coba lagi
                  </Button>
                }
                className="w-full max-w-[320px]"
                title="Data pengguna gagal dimuat."
              >
                Periksa koneksi lalu coba kembali.
              </ErrorState>
            </div>
          ) : visible.length ? (
            <table>
              <thead>
                <tr>
                  <th>Nama</th>
                  <th>Email</th>
                  <th>Peran</th>
                  <th>Kelas atau Mapel</th>
                  <th>Status</th>
                  <th>Aksi</th>
                </tr>
              </thead>
              <tbody>
                {pagedUsers.map((user) => (
                  <tr key={user.email}>
                    <td>
                      <div className="flex items-center gap-2">
                        <Avatar>
                          {user.name
                            .split(' ')
                            .map((word) => word[0])
                            .slice(0, 2)
                            .join('')}
                        </Avatar>
                        <b className="text-[10px]">{user.name}</b>
                      </div>
                    </td>
                    <td>{user.email}</td>
                    <td>{user.role}</td>
                    <td>{user.classOrSubject}</td>
                    <td>
                      <Badge tone={user.status === 'Aktif' ? 'green' : 'neutral'}>
                        {user.status}
                      </Badge>
                    </td>
                    <td>
                      <div className="flex items-center gap-[9px]">
                        <button
                          className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-brand"
                          onClick={() => {
                            setSelectedUser(user)
                            setModal('edit')
                          }}
                          type="button"
                        >
                          Ubah
                        </button>
                        <button
                          className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-brand"
                          onClick={() =>
                            setConfirmAction({ type: 'reset', name: user.name })
                          }
                          type="button"
                        >
                          Reset password
                        </button>
                        <button
                          className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-muted"
                          onClick={() =>
                            setConfirmAction({ type: 'status', name: user.name })
                          }
                          type="button"
                        >
                          {user.status === 'Aktif' ? 'Nonaktifkan' : 'Aktifkan'}
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          ) : (
            <div className="flex min-h-[230px] flex-col items-center justify-center p-5 text-center text-muted">
              <Icon name="search" size={24} />
              <b className="mt-2 block text-[11px] text-ink">
                Pengguna tidak ditemukan
              </b>
              <span className="mt-[3px] block text-[8px]">
                Ubah pencarian atau filter yang dipilih.
              </span>
            </div>
          )}
        </div>

        <div className="flex items-center gap-[6px] border-t border-line bg-[#f6f8f7] p-[10px_15px] text-[8px] text-muted">
          <Icon name="info" size={15} /> Akun dinonaktifkan, bukan dihapus, agar nilai
          dan riwayat tetap utuh.
        </div>

        <div className="flex items-center justify-end gap-[14px] p-[13px]">
          <button
            className="rounded-[6px] border border-line bg-surface p-[6px_9px] text-[8px] disabled:opacity-45"
            disabled={pageNumber === 1}
            onClick={() => setPageNumber((value) => value - 1)}
            type="button"
          >
            Sebelumnya
          </button>
          <span className="text-[8px] text-muted">
            Halaman {pageNumber} dari {totalPages} · 10 baris per halaman
          </span>
          <button
            className="rounded-[6px] border border-line bg-surface p-[6px_9px] text-[8px] disabled:opacity-45"
            disabled={pageNumber === totalPages}
            onClick={() => setPageNumber((value) => value + 1)}
            type="button"
          >
            Berikutnya
          </button>
        </div>
      </section>

      {modal === 'add' && (
        <Modal variant="admin">
          <header className="mb-[18px] flex items-start justify-between">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                AKUN BARU
              </span>
              <h2 className="m-0 font-heading text-[18px]">Tambah Pengguna</h2>
            </div>
            <button
              className="border-0 bg-transparent"
              onClick={() => setModal(null)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <div className="flex flex-col gap-[13px]">
            <label className="text-[10px] font-bold">
              Nama lengkap
              <input className={fieldClass} defaultValue="Citra Lestari" />
            </label>
            <label className="text-[10px] font-bold">
              Email
              <input
                className={fieldClass}
                defaultValue="citra@learntrace.demo"
                type="email"
              />
            </label>
            <label className="text-[10px] font-bold">
              Peran
              <select
                className={fieldClass}
                onChange={(event) => setNewRole(event.target.value as 'Siswa' | 'Guru')}
                value={newRole}
              >
                <option>Siswa</option>
                <option>Guru</option>
              </select>
            </label>
            {newRole === 'Siswa' ? (
              <label className="text-[10px] font-bold">
                Kelas (opsional)
                <select className={fieldClass}>
                  <option>Belum ada kelas</option>
                  <option>Kelas A</option>
                  <option>Kelas B</option>
                </select>
              </label>
            ) : (
              <label className="text-[10px] font-bold">
                Mapel
                <select className={fieldClass}>
                  <option>Pemrograman Dasar</option>
                  <option>Basis Data</option>
                </select>
              </label>
            )}
          </div>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setModal(null)}>
              Batal
            </Button>
            <Button
              onClick={() => {
                setUsers((current) => [
                  ...current,
                  {
                    name: 'Citra Lestari',
                    email: 'citra@learntrace.demo',
                    role: newRole,
                    classOrSubject:
                      newRole === 'Siswa' ? 'Kelas A' : 'Pemrograman Dasar',
                    status: 'Aktif',
                  },
                ])
                setModal('password')
              }}
            >
              Simpan akun
            </Button>
          </div>
        </Modal>
      )}

      {modal === 'edit' && selectedUser && (
        <Modal variant="admin">
          <header className="mb-[18px] flex items-start justify-between">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                PENGELOLAAN AKUN
              </span>
              <h2 className="m-0 font-heading text-[18px]">Ubah Pengguna</h2>
            </div>
            <button
              className="border-0 bg-transparent"
              onClick={() => setModal(null)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <div className="flex flex-col gap-[13px]">
            <label className="text-[10px] font-bold">
              Nama lengkap
              <input className={fieldClass} defaultValue={selectedUser.name} />
            </label>
            <label className="text-[10px] font-bold">
              Email
              <input className={fieldClass} disabled value={selectedUser.email} />
            </label>
            <label className="text-[10px] font-bold">
              Peran
              <input className={fieldClass} disabled value={selectedUser.role} />
            </label>
            {selectedUser.role === 'Siswa' ? (
              <label className="text-[10px] font-bold">
                Kelas
                <select
                  className={fieldClass}
                  defaultValue={selectedUser.classOrSubject}
                >
                  <option>Belum ada kelas</option>
                  <option>Kelas A</option>
                  <option>Kelas B</option>
                </select>
              </label>
            ) : (
              <>
                <label className="text-[10px] font-bold">
                  Mapel
                  <select
                    className={fieldClass}
                    defaultValue={selectedUser.classOrSubject}
                  >
                    <option>Pemrograman Dasar</option>
                    <option>Basis Data</option>
                  </select>
                </label>
                {selectedUser.name === 'Dr. Budi Santoso' && (
                  <div className="flex items-center gap-[7px] rounded-[7px] border border-[#ecd3d8] bg-[#fbf0f1] p-[10px] text-[9px] text-[#8b4f5c]">
                    Guru ini sudah terhubung ke 2 kelas lewat mapel lama. Lepaskan
                    dulu dari kelas tersebut.
                  </div>
                )}
              </>
            )}
          </div>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setModal(null)}>
              Batal
            </Button>
            <Button
              disabled={selectedUser.name === 'Dr. Budi Santoso'}
              onClick={() => setModal(null)}
            >
              Simpan perubahan
            </Button>
          </div>
        </Modal>
      )}

      {modal === 'password' && (
        <Modal variant="compact">
          <span className="mx-auto mb-[13px] flex h-[48px] w-[48px] items-center justify-center rounded-full border border-[#c9e1d5] bg-brand-soft text-brand">
            <Icon name="check" size={23} />
          </span>
          <h2 className="mb-[6px] mt-0 text-center font-heading text-[18px]">
            Akun berhasil dibuat
          </h2>
          <div className="mt-[14px] grid grid-cols-[1fr_auto_auto] gap-[7px] rounded-lg bg-brand-soft p-3">
            <span className="col-span-3 text-[8px]">Password awal</span>
            <code className="text-[14px] font-bold text-brand">Lt-84Kp20</code>
            <button
              className="flex items-center gap-1 rounded-[6px] border border-line bg-surface p-[5px_8px] text-[8px]"
              onClick={() => navigator.clipboard?.writeText('Lt-84Kp20')}
              type="button"
            >
              <Icon name="clipboard" size={15} /> Salin
            </button>
            <p className="col-span-3 m-0 text-[7px] text-muted">
              Password hanya ditampilkan sekali. Salin sekarang.
            </p>
          </div>
          <Button className="mt-4 w-full" onClick={() => setModal(null)}>
            Selesai
          </Button>
        </Modal>
      )}

      {modal === 'csv' && (
        <Modal variant="wide">
          <header className="mb-[18px] flex items-start justify-between">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                IMPOR MASSAL
              </span>
              <h2 className="m-0 font-heading text-[18px]">
                Impor Pengguna dari CSV
              </h2>
            </div>
            <button
              className="border-0 bg-transparent"
              onClick={() => setModal(null)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <div className="mb-5 grid grid-cols-[150px_1fr] gap-3 max-[760px]:grid-cols-1">
            <Button
              variant="secondary"
              onClick={() =>
                downloadCsv('templat-pengguna.csv', 'nama,email,peran,kelas,mapel\n')
              }
            >
              Unduh templat
            </Button>
            <label className="flex min-h-[95px] flex-col items-center justify-center rounded-lg border border-dashed border-[#b5c5bd] p-3 text-brand">
              <Icon name="plus" size={20} />
              <b className="mt-[5px] text-[9px]">Pilih atau letakkan file CSV</b>
              <span className="text-[7px] text-muted">Maksimal 500 baris</span>
              <input accept=".csv" className="hidden" type="file" />
            </label>
          </div>
          <h3 className="font-heading text-[12px]">Pratinjau</h3>
          <div className="overflow-x-auto">
            <table>
              <thead>
                <tr>
                  <th>Baris</th>
                  <th>Nama</th>
                  <th>Email</th>
                  <th>Peran</th>
                  <th>Kelas</th>
                  <th>Mapel</th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                <tr>
                  <td>2</td>
                  <td>Dewi Lestari</td>
                  <td>dewi@learntrace.demo</td>
                  <td>Siswa</td>
                  <td>Kelas B</td>
                  <td>—</td>
                  <td>
                    <Badge tone="green">Valid</Badge>
                  </td>
                </tr>
                <tr className="bg-[#fff9f5]">
                  <td>3</td>
                  <td>Andi Pratama</td>
                  <td>andi@learntrace.demo</td>
                  <td>Siswa</td>
                  <td>Kelas B</td>
                  <td>—</td>
                  <td>
                    <Badge tone="pink">Email ganda</Badge>
                  </td>
                </tr>
                <tr className="bg-[#fff9f5]">
                  <td>4</td>
                  <td>Fina Putri</td>
                  <td>fina@learntrace.demo</td>
                  <td>Siswa</td>
                  <td>Kelas C</td>
                  <td>—</td>
                  <td>
                    <Badge tone="pink">Kelas tidak ditemukan</Badge>
                  </td>
                </tr>
                <tr className="bg-[#fff9f5]">
                  <td>5</td>
                  <td>Maya Ananda</td>
                  <td>maya.baru@learntrace.demo</td>
                  <td>Siswa</td>
                  <td>Kelas B</td>
                  <td>—</td>
                  <td>
                    <Badge tone="amber">Sudah punya kelas</Badge>
                    <div className="mt-[5px] flex items-center gap-[9px]">
                      <button
                        className="border-0 bg-transparent text-[8px] font-bold text-brand"
                        type="button"
                      >
                        Pindahkan
                      </button>
                      <button
                        className="border-0 bg-transparent text-[8px] font-bold text-muted"
                        type="button"
                      >
                        Lewati
                      </button>
                    </div>
                  </td>
                </tr>
                <tr>
                  <td>6</td>
                  <td>Joko Saputra</td>
                  <td>joko@learntrace.demo</td>
                  <td>Siswa</td>
                  <td>Kelas A</td>
                  <td>—</td>
                  <td>
                    <Badge tone="green">Valid</Badge>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setModal(null)}>
              Batal
            </Button>
            <Button onClick={() => setModal('csv-result')}>
              Impor 2 baris valid
            </Button>
          </div>
        </Modal>
      )}

      {modal === 'csv-result' && (
        <Modal variant="compact">
          <span className="mx-auto mb-[13px] flex h-[48px] w-[48px] items-center justify-center rounded-full border border-[#c9e1d5] bg-brand-soft text-brand">
            <Icon name="check" size={23} />
          </span>
          <h2 className="mb-[6px] mt-0 text-center font-heading text-[18px]">
            Impor selesai
          </h2>
          <div className="my-5 mb-3 grid grid-cols-2 rounded-[9px] bg-[#f4f7f5]">
            <div className="border-r border-line p-[14px] text-center">
              <strong className="block font-heading text-[22px]">2</strong>
              <span className="block text-[8px] text-muted">Berhasil</span>
            </div>
            <div className="p-[14px] text-center">
              <strong className="block font-heading text-[22px]">3</strong>
              <span className="block text-[8px] text-muted">Gagal</span>
            </div>
          </div>
          <p className="text-[11px] text-muted">
            Daftar password hanya tersedia sekarang.
          </p>
          <div className="flex flex-col gap-2">
            <Button
              variant="secondary"
              onClick={() =>
                downloadCsv(
                  'password-awal.csv',
                  'nama,email,password_awal\nDewi Lestari,dewi@learntrace.demo,Lt-84Kp20\n',
                )
              }
            >
              Unduh daftar password awal (CSV)
            </Button>
            <Button
              variant="secondary"
              onClick={() =>
                downloadCsv(
                  'baris-bermasalah.csv',
                  'baris,email,masalah\n3,andi@learntrace.demo,Email ganda\n',
                )
              }
            >
              Unduh laporan baris bermasalah (CSV)
            </Button>
            <Button onClick={() => setModal(null)}>Selesai</Button>
          </div>
        </Modal>
      )}

      {modal === 'reset-password' && (
        <Modal variant="compact">
          <h2 className="mb-[6px] mt-0 font-heading text-[18px]">
            Password baru dibuat
          </h2>
          <div className="mt-[14px] grid grid-cols-[1fr_auto_auto] gap-[7px] rounded-lg bg-brand-soft p-3">
            <span className="col-span-3 text-[8px]">Password awal baru</span>
            <code className="text-[14px] font-bold text-brand">Lt-92Rs41</code>
            <button
              className="flex items-center gap-1 rounded-[6px] border border-line bg-surface p-[5px_8px] text-[8px]"
              onClick={() => navigator.clipboard?.writeText('Lt-92Rs41')}
              type="button"
            >
              <Icon name="clipboard" size={15} /> Salin
            </button>
            <p className="col-span-3 m-0 text-[7px] text-muted">
              Password hanya ditampilkan sekali. Salin sekarang. Pengguna wajib
              menggantinya saat login berikutnya.
            </p>
          </div>
          <Button className="mt-4 w-full" onClick={() => setModal(null)}>
            Selesai
          </Button>
        </Modal>
      )}

      {confirmAction && (
        <Modal variant="compact">
          <div className="mb-4 flex h-[42px] w-[42px] items-center justify-center rounded-[9px] bg-brand-soft text-brand">
            <Icon name="info" />
          </div>
          <h2 className="mb-[6px] mt-0 font-heading text-[18px]">
            {confirmAction.type === 'reset'
              ? 'Reset password?'
              : `${
                  users.find((user) => user.name === confirmAction.name)?.status ===
                  'Aktif'
                    ? 'Nonaktifkan'
                    : 'Aktifkan'
                } akun?`}
          </h2>
          <p className="text-[11px] text-muted">
            {confirmAction.type === 'reset'
              ? `Password awal baru akan dibuat untuk ${confirmAction.name}.`
              : confirmAction.name === 'Dr. Budi Santoso'
                ? 'Guru ini masih memiliki 3 tugas aktif di 2 kelas. Ganti guru pada kelas-mapel terkait agar siswa tetap terlayani.'
                : `Status akun ${confirmAction.name} akan diubah. Riwayat tetap tersimpan.`}
          </p>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setConfirmAction(null)}>
              Batal
            </Button>
            <Button
              onClick={() => {
                if (confirmAction.type === 'status') toggleStatus(confirmAction.name)
                if (confirmAction.type === 'reset') setModal('reset-password')
                setConfirmAction(null)
              }}
            >
              {confirmAction.type === 'status' &&
              confirmAction.name === 'Dr. Budi Santoso'
                ? 'Tetap nonaktifkan'
                : 'Konfirmasi'}
            </Button>
          </div>
        </Modal>
      )}
    </Page>
  )
}
