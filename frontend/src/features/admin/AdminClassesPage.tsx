import { useState } from 'react'
import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Modal } from '../../components/app/Modal'
import { Page, PageHeader } from '../../components/app/Page'
import { TaskSymbol } from '../../components/app/TaskSymbol'

export function AdminClassesPage() {
  const go = useGo()
  const [create, setCreate] = useState(false)

  return (
    <Page>
      <PageHeader
        action={
          <Button onClick={() => setCreate(true)}>
            <Icon name="plus" size={16} /> Buat Kelas
          </Button>
        }
        copy="Kelas tidak memiliki guru pengampu tunggal."
        eyebrow="ADMINISTRASI"
        title="Kelas"
      />

      <div className="grid grid-cols-2 gap-3 max-[760px]:grid-cols-1">
        {[
          [1, 'Kelas A', '32', '2'],
          [2, 'Kelas B', '30', '1'],
        ].map((item) => (
          <article
            className="flex items-center gap-[14px] rounded-[11px] border border-line bg-surface p-[19px] max-[760px]:flex-wrap max-[760px]:items-start"
            key=            {item[1]}
          >
            <TaskSymbol>KA</TaskSymbol>
            <div className="flex-1">
              <h2 className="mb-[3px] font-heading text-[15px]">{item[0]}</h2>
              <p className="m-0 text-[8px] text-muted">
                <b>{item[2]}</b> siswa · <b>{item[3]}</b> mapel
              </p>
            </div>
            <Button
              className="max-[760px]:ml-[62px]"
              onClick={() => go(paths.admin.classDetail(item[0]))}
              variant="secondary"
            >
              Kelola <Icon name="arrow" size={15} />
            </Button>
          </article>
        ))}
      </div>

      {create && (
        <Modal variant="compact">
          <header className="mb-[18px] flex items-start justify-between">
            <h2 className="m-0 font-heading text-[18px]">Buat Kelas</h2>
            <button
              className="border-0 bg-transparent"
              onClick={() => setCreate(false)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <label className="block text-[10px] font-bold">
            Nama kelas
            <input
              className="mt-[6px] block w-full rounded-lg border border-line p-[10px]"
              defaultValue="Kelas C"
            />
          </label>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setCreate(false)}>
              Batal
            </Button>
            <Button onClick={() => setCreate(false)}>Buat Kelas</Button>
          </div>
        </Modal>
      )}
    </Page>
  )
}
