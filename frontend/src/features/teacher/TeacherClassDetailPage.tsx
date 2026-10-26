import { paths } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Avatar } from '../../components/app/Avatar'
import { Badge } from '../../components/app/Badge'
import { Icon } from '../../components/app/Icon'
import { BackLink } from '../../components/app/links'
import { Page, PageHeader } from '../../components/app/Page'

const names = [
  'Andi Pratama',
  'Siti Nurhaliza',
  'Maya Ananda',
  'Farhan Akbar',
  'Citra Lestari',
]

export function TeacherClassDetailPage() {
  const go = useGo()

  return (
    <Page>
      <BackLink onClick={() => go(paths.teacher.classes)}>
        Kembali ke Kelas
      </BackLink>

      <PageHeader
        copy="Pemrograman Dasar · 32 siswa"
        eyebrow="KELAS YANG DIAJAR"
        title="Kelas A"
      />

      <div className="my-[13px] mb-[17px] flex items-center gap-[7px] rounded-lg border border-[#d5e2db] bg-[#edf4f0] p-[10px_12px] text-[9px] text-[#557165]">
        <Icon name="info" size={16} /> Kelas dan anggota dikelola oleh Admin.
      </div>

      <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
        <div className="flex items-center justify-between p-5">
          <div>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              DAFTAR SISWA
            </span>
            <h2 className="m-0 font-heading text-[17px]">Anggota kelas</h2>
          </div>
        </div>
        <div className="overflow-x-auto">
          <table>
            <thead>
              <tr>
                <th>Nama</th>
                <th>Email</th>
                <th>Status akun</th>
              </tr>
            </thead>
            <tbody>
              {names.map((name) => (
                <tr key={name}>
                  <td>
                    <div className="flex items-center gap-2">
                      <Avatar>
                        {name
                          .split(' ')
                          .map((word) => word[0])
                          .join('')}
                      </Avatar>
                      <b className="text-[10px]">{name}</b>
                    </div>
                  </td>
                  <td>{name.toLowerCase().replaceAll(' ', '.')}@learntrace.demo</td>
                  <td>
                    <Badge tone="green">Aktif</Badge>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </Page>
  )
}
