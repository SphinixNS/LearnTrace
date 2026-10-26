import { useState } from 'react'
import { auditRows } from '../../app/data'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Page, PageHeader } from '../../components/app/Page'
import { ErrorState, LoadingState } from '../../components/app/states'

export function AuditLogPage() {
  const [filter, setFilter] = useState('semua')
  const [pageNumber, setPageNumber] = useState(1)
  const [tableState, setTableState] = useState<'ready' | 'loading' | 'error'>('ready')

  const visible = auditRows.filter(
    (row) => filter === 'semua' || row[4] === filter,
  )

  return (
    <Page>
      <PageHeader
        copy="Riwayat tindakan administrasi pada sistem."
        eyebrow="ADMINISTRASI"
        title="Log Audit"
      />

      <div className="-mt-[10px] mb-[17px] flex items-center gap-[7px] rounded-lg border border-[#d5e2db] bg-[#edf4f0] p-[10px_12px] text-[9px] text-[#557165]">
        <Icon name="info" size={16} /> Log audit hanya mencatat tindakan administrasi
        dan login. Tidak memuat jawaban atau aktivitas pengerjaan siswa.
      </div>

      <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
        <div className="flex items-center gap-[9px] p-[17px] max-[760px]:flex-col max-[760px]:items-stretch">
          <select
            className="rounded-[7px] border border-line bg-surface p-[9px] text-[9px]"
            onChange={(event) => setFilter(event.target.value)}
          >
            <option value="semua">Semua jenis aksi</option>
            <option value="login">Login</option>
            <option value="akun">Akun</option>
            <option value="kelas">Kelas</option>
            <option value="mapel">Mapel</option>
            <option value="pengaturan">Pengaturan</option>
          </select>
          <label className="text-[8px] text-muted">
            Dari
            <input
              className="ml-[5px] rounded-[7px] border border-line bg-surface p-[9px] text-[9px]"
              defaultValue="2026-05-01"
              type="date"
            />
          </label>
          <label className="text-[8px] text-muted">
            Sampai
            <input
              className="ml-[5px] rounded-[7px] border border-line bg-surface p-[9px] text-[9px]"
              defaultValue="2026-05-12"
              type="date"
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
              <LoadingState className="max-w-[320px]">Memuat log audit...</LoadingState>
            </div>
          ) : tableState === 'error' ? (
            <div className="flex min-h-[230px] items-center justify-center p-6">
              <ErrorState
                action={
                  <Button onClick={() => setTableState('ready')} variant="secondary">
                    Coba lagi
                  </Button>
                }
                className="w-full max-w-[320px]"
                title="Log audit gagal dimuat."
              />
            </div>
          ) : visible.length ? (
            <table>
              <thead>
                <tr>
                  <th>Waktu server</th>
                  <th>Pelaku</th>
                  <th>Aksi</th>
                  <th>Target</th>
                </tr>
              </thead>
              <tbody>
                {visible
                  .slice((pageNumber - 1) * 5, pageNumber * 5)
                  .map((row) => (
                    <tr key={row[0]}>
                      <td>
                        <time>{row[0]}</time>
                      </td>
                      <td>{row[1]}</td>
                      <td>
                        <Badge tone={row[2].includes('gagal') ? 'pink' : 'neutral'}>
                          {row[2]}
                        </Badge>
                      </td>
                      <td>{row[3]}</td>
                    </tr>
                  ))}
              </tbody>
            </table>
          ) : (
            <div className="flex min-h-[230px] flex-col items-center justify-center p-5 text-center text-muted">
              <b className="block text-[11px] text-ink">
                Tidak ada log pada filter ini
              </b>
              <span className="mt-[3px] block text-[8px]">
                Pilih jenis aksi atau rentang tanggal lain.
              </span>
            </div>
          )}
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
          <span className="text-[8px] text-muted">Halaman {pageNumber} dari 2</span>
          <button
            className="rounded-[6px] border border-line bg-surface p-[6px_9px] text-[8px] disabled:opacity-45"
            disabled={pageNumber === 2}
            onClick={() => setPageNumber((value) => value + 1)}
            type="button"
          >
            Berikutnya
          </button>
        </div>
      </section>
    </Page>
  )
}
