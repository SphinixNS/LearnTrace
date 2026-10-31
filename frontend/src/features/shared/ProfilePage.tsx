import { useNavigate } from 'react-router-dom'
import { paths } from '../../app/paths'
import type { Role } from '../../app/types'
import { Badge } from '../../components/app/Badge'
import { Button } from '../../components/app/Button'
import { ContentCard, Eyebrow, Page, PageHeader } from '../../components/app/Page'
import { ResourceState } from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type { User } from '../../lib/types'
import { useResource } from '../../lib/useResource'

const roleLabel: Record<Role, string> = {
  student: 'Siswa',
  teacher: 'Guru',
  admin: 'Admin',
}

function initials(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean)
  return words.length > 1
    ? `${words[0][0]}${words[1][0]}`.toUpperCase()
    : (words[0]?.slice(0, 2).toUpperCase() ?? 'U')
}

export function ProfilePage() {
  const navigate = useNavigate()
  const resource = useResource<User>(endpoints.auth.me)

  if (resource.status !== 'ready') {
    return (
      <ResourceState
        emptyDescription="Data profil akun ini belum tersedia."
        emptyTitle="Profil belum tersedia"
        resource={resource}
      />
    )
  }

  const profile = resource.data
  const classes = profile.classes.map((item) => item.name).join(', ')
  const suffix =
    profile.role === 'student' && profile.class_name
      ? ` · ${profile.class_name}`
      : profile.role === 'teacher' && profile.subject_name
        ? ` · ${profile.subject_name}`
        : ''

  return (
    <Page>
      <PageHeader copy="Informasi akun kamu yang tersimpan di server." eyebrow="AKUN" title="Profil" />

      <section className="mb-[15px] flex items-center gap-[15px] rounded-[12px] bg-dark p-[25px] text-white">
        <div className="flex h-[60px] w-[60px] items-center justify-center rounded-full bg-[rgba(255,255,255,0.1)] font-heading text-[18px] font-extrabold">
          {initials(profile.name)}
        </div>
        <div>
          <h2 className="mb-[3px] font-heading text-[20px]">{profile.name}</h2>
          <p className="m-0 text-[10px] text-[#afc2ba]">
            {roleLabel[profile.role]}
            {suffix}
          </p>
        </div>
        <Badge className="ml-auto" tone={profile.is_active ? 'green' : 'neutral'}>
          {profile.is_active ? 'Aktif' : 'Nonaktif'}
        </Badge>
      </section>

      <ContentCard className="grid grid-cols-3 gap-5">
        <div>
          <span className="block text-[9px] text-muted">Nama lengkap</span>
          <b className="mt-1 block text-[11px]">{profile.name}</b>
        </div>
        <div>
          <span className="block text-[9px] text-muted">Peran</span>
          <b className="mt-1 block text-[11px]">{roleLabel[profile.role]}</b>
        </div>
        <div>
          <span className="block text-[9px] text-muted">Email</span>
          <b className="mt-1 block text-[11px]">{profile.email}</b>
        </div>
        {profile.role === 'student' && (
          <div>
            <span className="block text-[9px] text-muted">Kelas</span>
            <b className="mt-1 block text-[11px]">{profile.class_name ?? '-'}</b>
          </div>
        )}
        {profile.role === 'teacher' && (
          <>
            <div>
              <span className="block text-[9px] text-muted">Mapel</span>
              <b className="mt-1 block text-[11px]">{profile.subject_name ?? '-'}</b>
            </div>
            <div>
              <span className="block text-[9px] text-muted">Kelas yang diajar</span>
              <b className="mt-1 block text-[11px]">{classes || '-'}</b>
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
        <Button
          variant="secondary"
          onClick={() => navigate(paths.password, { state: { fromProfile: true } })}
        >
          Ganti password
        </Button>
      </ContentCard>
    </Page>
  )
}
