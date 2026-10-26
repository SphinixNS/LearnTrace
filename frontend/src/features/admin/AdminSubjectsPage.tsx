import { useState } from 'react'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Modal } from '../../components/app/Modal'
import { Page, PageHeader } from '../../components/app/Page'
import { ErrorState, LoadingState } from '../../components/app/states'

export function AdminSubjectsPage() {
  const [modal, setModal] = useState<null | 'add' | 'edit'>(null)
  const [query, setQuery] = useState('')
  const [tableState, setTableState] = useState<'ready' | 'loading' | 'error'>('ready')

  const subjects = [
    ['Pemrograman Dasar', 'Dr. Budi Santoso, Rina Wulandari', '2', '2'],
    ['Basis Data', 'Siti Rahmawati', '1', '1'],
  ].filter((item) => item[0].toLowerCase().includes(query.toLowerCase()))

  return (
    <Page>
      <PageHeader
        action={
          <Button onClick={() => setModal('add')}>
            <Icon name="plus" size={16} /> Tambah Mapel
          </Button>
        }
        copy="Setiap guru memegang tepat satu mapel."
        eyebrow="ADMINISTRASI"
        title="Mapel"
      />

      <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
        <div className="flex items-center justify-between p-5 max-[760px]:flex-col max-[760px]:items-stretch max-[760px]:gap-3">
          <label className="flex w-full max-w-[280px] items-center gap-2 rounded-lg border border-line bg-surface px-[11px] text-muted max-[760px]:max-w-none">
            <Icon name="search" size={16} />
            <input
              className="h-[30px] w-full border-0 bg-transparent text-[9px] outline-none"
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Cari mapel..."
            />
          </label>
          <button
            className="flex items-center gap-[5px] rounded-[7px] border border-line bg-surface p-[8px_10px] text-[8px] font-bold text-brand"
            onClick={() => {
              setTableState('loading')
              window.setTimeout(
                () => setTableState(tableState === 'ready' ? 'error' : 'ready'),
                650,
              )
            }}
            type="button"
          >
            <Icon name="arrow" size={14} /> Muat ulang
          </button>
        </div>

        <div className="overflow-x-auto">
          {tableState === 'loading' ? (
            <div className="flex min-h-[230px] items-center justify-center p-6">
              <LoadingState className="max-w-[320px]">Memuat mapel...</LoadingState>
            </div>
          ) : tableState === 'error' ? (
            <div className="flex min-h-[230px] items-center justify-center p-6">
              <ErrorState
                action={
                  <Button
                    onClick={() => setTableState('ready')}
                    variant="secondary"
                  >
                    Coba lagi
                  </Button>
                }
                className="w-full max-w-[320px]"
                title="Data mapel gagal dimuat."
              />
            </div>
          ) : subjects.length ? (
            <table>
              <thead>
                <tr>
                  <th>Nama Mapel</th>
                  <th>Guru</th>
                  <th>Jumlah Guru</th>
                  <th>Jumlah Kelas</th>
                  <th>Aksi</th>
                </tr>
              </thead>
              <tbody>
                {subjects.map((item) => (
                  <tr key={item[0]}>
                    <td>
                      <b>{item[0]}</b>
                    </td>
                    <td title={item[1]}>
                      {item[3] === '2' ? '2 guru' : item[1]}
                    </td>
                    <td>{item[3]} guru</td>
                    <td>{item[2]} kelas</td>
                    <td>
                      <div className="flex items-center gap-[9px]">
                        <button
                          className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-brand"
                          onClick={() => setModal('edit')}
                          type="button"
                        >
                          Ubah
                        </button>
                        <button
                          className="whitespace-nowrap border-0 bg-transparent text-[8px] font-bold text-[#a9b1ad]"
                          disabled
                          title="Mapel masih dipakai oleh kelas"
                          type="button"
                        >
                          Hapus
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          ) : (
            <div className="flex min-h-[230px] flex-col items-center justify-center p-5 text-center text-muted">
              <b className="block text-[11px] text-ink">Mapel tidak ditemukan</b>
              <span className="mt-[3px] block text-[8px]">Ubah kata pencarian.</span>
            </div>
          )}
        </div>

        <div className="flex items-center gap-[6px] border-t border-line bg-[#f6f8f7] p-[10px_15px] text-[8px] text-muted">
          Mapel yang masih digunakan kelas tidak dapat dihapus.
        </div>
      </section>

      {modal && (
        <Modal variant="compact">
          <header className="mb-[18px] flex items-start justify-between">
            <h2 className="m-0 font-heading text-[18px]">
              {modal === 'edit' ? 'Ubah Mapel' : 'Tambah Mapel'}
            </h2>
            <button
              className="border-0 bg-transparent"
              onClick={() => setModal(null)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <label className="block text-[10px] font-bold">
            Nama mapel
            <input
              className="mt-[6px] block w-full rounded-lg border border-line p-[10px]"
              defaultValue={modal === 'edit' ? 'Pemrograman Dasar' : 'Algoritma'}
            />
          </label>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setModal(null)}>
              Batal
            </Button>
            <Button onClick={() => setModal(null)}>Simpan</Button>
          </div>
        </Modal>
      )}
    </Page>
  )
}
