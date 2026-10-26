import { useState } from 'react'
import type { Role } from '../../app/types'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { Icon } from '../../components/app/Icon'
import { Modal } from '../../components/app/Modal'
import { ContentCard, Eyebrow, Page, PageHeader } from '../../components/app/Page'

const profileByRole: Record<
  Role,
  { name: string; label: string; initials: string; email: string; suffix: string }
> = {
  student: {
    name: 'Andi Pratama',
    label: 'Siswa',
    initials: 'AP',
    email: 'andi@learntrace.demo',
    suffix: ' · Kelas A',
  },
  teacher: {
    name: 'Dr. Budi Santoso',
    label: 'Guru',
    initials: 'BS',
    email: 'budi@learntrace.demo',
    suffix: ' · Pemrograman Dasar',
  },
  admin: {
    name: 'Admin LearnTrace',
    label: 'Admin',
    initials: 'AL',
    email: 'admin@learntrace.demo',
    suffix: ' · Akun utama',
  },
}

export function ProfilePage({ role }: { role: Role }) {
  const [change, setChange] = useState(false)
  const profile = profileByRole[role]

  return (
    <Page>
      <PageHeader copy="Lihat informasi akun demo kamu." eyebrow="AKUN" title="Profil" />

      <section className="mb-[15px] flex items-center gap-[15px] rounded-[12px] bg-dark p-[25px] text-white">
        <div className="flex h-[60px] w-[60px] items-center justify-center rounded-full bg-[rgba(255,255,255,0.1)] font-heading text-[18px] font-extrabold">
          {profile.initials}
        </div>
        <div>
          <h2 className="mb-[3px] font-heading text-[20px]">{profile.name}</h2>
          <p className="m-0 text-[10px] text-[#afc2ba]">
            {profile.label}
            {profile.suffix}
          </p>
        </div>
        <Badge className="ml-auto" tone="green">
          Aktif
        </Badge>
      </section>

      <ContentCard className="grid grid-cols-3 gap-5">
        <div>
          <span className="block text-[9px] text-muted">Nama lengkap</span>
          <b className="mt-1 block text-[11px]">{profile.name}</b>
        </div>
        <div>
          <span className="block text-[9px] text-muted">Peran</span>
          <b className="mt-1 block text-[11px]">{profile.label}</b>
        </div>
        <div>
          <span className="block text-[9px] text-muted">Email</span>
          <b className="mt-1 block text-[11px]">{profile.email}</b>
        </div>
        {role === 'student' && (
          <div>
            <span className="block text-[9px] text-muted">Kelas</span>
            <b className="mt-1 block text-[11px]">Kelas A</b>
          </div>
        )}
        {role === 'teacher' && (
          <>
            <div>
              <span className="block text-[9px] text-muted">Mapel</span>
              <b className="mt-1 block text-[11px]">Pemrograman Dasar</b>
            </div>
            <div>
              <span className="block text-[9px] text-muted">Kelas yang diajar</span>
              <b className="mt-1 block text-[11px]">Kelas A, Kelas B</b>
            </div>
          </>
        )}
      </ContentCard>

      <ContentCard className="flex items-center justify-between max-[760px]:flex-col max-[760px]:items-start max-[760px]:gap-[14px]">
        <div>
          <Eyebrow>KEAMANAN AKUN</Eyebrow>
          <h2 className="my-[3px] font-heading text-[18px]">Ganti password</h2>
          <p className="m-0 text-[9px] text-muted">
            Gunakan minimal 8 karakter dan jangan bagikan password.
          </p>
        </div>
        <Button variant="secondary" onClick={() => setChange(true)}>
          Ganti password
        </Button>
      </ContentCard>

      {change && (
        <Modal variant="compact" onClose={() => setChange(false)}>
          <header className="mb-4 flex items-start justify-between">
            <h2 className="m-0 font-heading text-[18px]">Ganti password</h2>
            <button
              className="border-0 bg-transparent"
              onClick={() => setChange(false)}
              type="button"
            >
              <Icon name="close" />
            </button>
          </header>
          <div className="flex flex-col gap-[13px]">
            <label className="block text-[10px] font-bold">
              Password lama
              <input
                className="mt-[6px] block w-full rounded-lg border border-line p-[10px]"
                type="password"
              />
            </label>
            <label className="block text-[10px] font-bold">
              Password baru
              <input
                className="mt-[6px] block w-full rounded-lg border border-line p-[10px]"
                placeholder="Minimal 8 karakter"
                type="password"
              />
            </label>
            <label className="block text-[10px] font-bold">
              Konfirmasi password
              <input
                className="mt-[6px] block w-full rounded-lg border border-line p-[10px]"
                type="password"
              />
            </label>
          </div>
          <div className="mt-5 flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setChange(false)}>
              Batal
            </Button>
            <Button onClick={() => setChange(false)}>Simpan password</Button>
          </div>
        </Modal>
      )}
    </Page>
  )
}
