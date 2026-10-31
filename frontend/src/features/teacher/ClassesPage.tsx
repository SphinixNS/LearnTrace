import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Page, PageHeader } from '../../components/app/Page'
import { TaskSymbol } from '../../components/app/TaskSymbol'

const coverClasses = ['bg-[#dcebe4]', 'bg-[#e3e9ef]', 'bg-[#ece7f1]']

export function ClassesPage() {
  const go = useGo()

  return (
    <Page>
      <PageHeader
        copy="Kelas tempat Anda mengajar Pemrograman Dasar."
        eyebrow="PENGAJARAN"
        title="Kelas"
      />

      <div className="grid grid-cols-3 gap-[14px] max-[1080px]:grid-cols-2 max-[760px]:grid-cols-1">
        {[
          [1, 'Kelas A', '32', '2'],
          [2, 'Kelas B', '30', '1'],
        ].map((item, index) => (
          <article
            className="overflow-hidden rounded-[12px] border border-line bg-surface"
            key={item[0]}
          >
            <div
              className={`relative h-[95px] p-[17px] ${coverClasses[index % 3]}`}
            >
              <span className="font-heading text-[8px] font-extrabold tracking-[0.12em] text-[#5f766c]">
                PEMROGRAMAN DASAR
              </span>
              <TaskSymbol className="absolute bottom-[-23px]">PD</TaskSymbol>
            </div>
            <div className="p-[33px_20px_20px]">
              <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
                PEMROGRAMAN DASAR
              </span>
              <h2 className="my-[5px] mb-[3px] font-heading text-[16px]">
                {item[1]}
              </h2>
              <p className="text-[9px] text-muted">Mapel yang Anda ajar</p>
              <div className="my-[17px] flex gap-[28px]">
                <span className="text-[9px] text-muted">
                  <b className="block font-heading text-[15px] text-ink">
                    {item[2]}
                  </b>{' '}
                  Siswa
                </span>
                <span className="text-[9px] text-muted">
                  <b className="block font-heading text-[15px] text-ink">
                    {item[3]}
                  </b>{' '}
                  Tugas aktif
                </span>
              </div>
              <Button
                className="mt-[18px] w-full"
                onClick={() => go(paths.teacher.classDetail(item[0]))}
                variant="secondary"
              >
                Lihat Kelas <Icon name="arrow" size={16} />
              </Button>
            </div>
          </article>
        ))}
      </div>

      <div className="my-[13px] mb-[17px] flex items-center gap-[7px] rounded-lg border border-[#d5e2db] bg-[#edf4f0] p-[10px_12px] text-[9px] text-[#557165]">
        <Icon name="info" size={16} /> Kelas dan anggota dikelola oleh Admin.
      </div>
    </Page>
  )
}
