import { auditRows } from '../../app/data'
import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Badge } from '../../components/app/Badge'
import { Icon } from '../../components/app/Icon'
import { ContentCard, Page, PageHeader } from '../../components/app/Page'

export function AdminDashboardPage() {
  const go = useGo()

  return (
    <Page>
      <PageHeader
        copy="Kelola struktur akun, kelas, dan layanan LearnTrace."
        eyebrow="ADMINISTRASI"
        title="Dashboard Admin"
      />

      <div className="mb-[24px] grid grid-cols-6 gap-[10px] max-[1080px]:grid-cols-3 max-[760px]:grid-cols-2">
        {[
          ['64', 'Siswa'],
          ['8', 'Guru'],
          ['2', 'Kelas'],
          ['2', 'Mapel'],
          ['4', 'Tugas aktif'],
        ].map((item) => (
          <article
            className="rounded-[10px] border border-line bg-surface p-[17px]"
            key={item[1]}
          >
            <strong className="block font-heading text-[22px]">{item[0]}</strong>
            <span className="mt-[3px] block text-[8px] text-muted">{item[1]}</span>
          </article>
        ))}
        <article className="rounded-[10px] border border-line bg-surface p-[17px]">
          <Badge tone="green">Tersambung</Badge>
          <span className="mt-[3px] block text-[8px] text-muted">Layanan AI</span>
        </article>
      </div>

      <div className="grid grid-cols-[1fr_1.2fr] gap-[15px] max-[1080px]:grid-cols-1">
        <ContentCard>
          <div className="mb-[13px] flex items-end justify-between">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                PERLU PERHATIAN
              </span>
              <h2 className="m-0 font-heading text-[18px] tracking-[-0.03em]">
                Struktur data
              </h2>
            </div>
          </div>
          <button
            className="flex w-full items-center gap-[11px] border-0 border-t border-line bg-transparent py-[13px] text-left"
            onClick={() => go(paths.admin.users)}
            type="button"
          >
            <span className="flex h-[34px] w-[34px] items-center justify-center rounded-[7px] bg-blue-soft text-blue">
              <Icon name="user" size={18} />
            </span>
            <span className="flex-1">
              <b className="block text-[10px]">2 siswa belum punya kelas</b>
              <small className="mt-[3px] block text-[8px] text-muted">
                Tempatkan siswa agar dapat menerima tugas.
              </small>
            </span>
            <Icon name="arrow" size={16} />
          </button>
          <button
            className="flex w-full items-center gap-[11px] border-0 border-t border-line bg-transparent py-[13px] text-left"
            onClick={() => go(paths.admin.classes)}
            type="button"
          >
            <span className="flex h-[34px] w-[34px] items-center justify-center rounded-[7px] bg-amber-soft text-amber">
              <Icon name="class" size={18} />
            </span>
            <span className="flex-1">
              <b className="block text-[10px]">
                Kelas B belum memiliki mapel Basis Data
              </b>
              <small className="mt-[3px] block text-[8px] text-muted">
                Tautkan mapel agar dapat digunakan di kelas.
              </small>
            </span>
            <span className="flex items-center gap-1 text-[10px] font-bold text-brand">
              Tautkan mapel
            </span>
          </button>
          <button
            className="flex w-full items-center gap-[11px] border-0 border-t border-line bg-transparent py-[13px] text-left"
            onClick={() => go(paths.admin.users)}
            type="button"
          >
            <span className="flex h-[34px] w-[34px] items-center justify-center rounded-[7px] bg-amber-soft text-amber">
              <Icon name="user" size={18} />
            </span>
            <span className="flex-1">
              <b className="block text-[10px]">
                Guru Rina Wulandari nonaktif tetapi masih menjadi pengampu di 1
                kelas-mapel
              </b>
              <small className="mt-[3px] block text-[8px] text-muted">
                Ganti guru pada kelas-mapel terkait.
              </small>
            </span>
            <Icon name="arrow" size={16} />
          </button>
        </ContentCard>

        <ContentCard>
          <div className="mb-[13px] flex items-end justify-between">
            <div>
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                AKTIVITAS TERBARU
              </span>
              <h2 className="m-0 font-heading text-[18px] tracking-[-0.03em]">
                Log Audit
              </h2>
            </div>
            <button
              className="flex items-center gap-1 border-0 bg-transparent text-[10px] font-bold text-brand"
              onClick={() => go(paths.admin.audit)}
              type="button"
            >
              Lihat semua <Icon name="arrow" size={15} />
            </button>
          </div>
          <div>
            {auditRows.slice(0, 5).map((row) => (
              <article
                className="grid grid-cols-[auto_1fr_auto] items-center gap-[10px] border-t border-line py-[10px]"
                key={row[0]}
              >
                <span className="h-[7px] w-[7px] rounded-full bg-brand" />
                <div>
                  <b className="block text-[9px]">{row[2]}</b>
                  <small className="block text-[7px] text-muted">
                    {row[3]} · {row[1]}
                  </small>
                </div>
                <time className="text-[7px] text-muted">{row[0].slice(6, 16)}</time>
              </article>
            ))}
          </div>
        </ContentCard>
      </div>
    </Page>
  )
}
