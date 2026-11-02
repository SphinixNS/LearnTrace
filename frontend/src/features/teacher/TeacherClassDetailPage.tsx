import { useParams } from 'react-router-dom'
import { paths, parseRecordId } from '../../app/paths'
import { useGo } from '../../app/useGo'
import { Avatar } from '../../components/app/Avatar'
import { Badge } from '../../components/app/Badge'
import { Icon } from '../../components/app/Icon'
import { BackLink } from '../../components/app/links'
import { Page, PageHeader } from '../../components/app/Page'
import { EmptyState, ResourceState } from '../../components/app/states'
import { endpoints } from '../../lib/endpoints'
import type {
  AssignmentStatus,
  TeacherClassAssignment,
  TeacherClassDetail,
} from '../../lib/types'
import { useResource } from '../../lib/useResource'

function formatDate(value: string) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }).format(date)
}

function statusLabel(status: AssignmentStatus) {
  if (status === 'published') return 'Terbit'
  if (status === 'closed') return 'Ditutup'
  return 'Draf'
}

function statusTone(status: AssignmentStatus) {
  if (status === 'published') return 'blue' as const
  if (status === 'closed') return 'neutral' as const
  return 'amber' as const
}

function AssignmentTable({
  assignments,
}: {
  assignments: TeacherClassAssignment[]
}) {
  return (
    <div className="overflow-x-auto">
      <table>
        <thead>
          <tr>
            <th>Judul tugas</th>
            <th>Status</th>
            <th>Tenggat</th>
          </tr>
        </thead>
        <tbody>
          {assignments.map((assignment) => (
            <tr key={assignment.id}>
              <td>
                <b className="text-[10px]">{assignment.title}</b>
              </td>
              <td>
                <Badge tone={statusTone(assignment.status)}>
                  {statusLabel(assignment.status)}
                </Badge>
              </td>
              <td>{formatDate(assignment.due_at)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

export function TeacherClassDetailPage() {
  const { classId } = useParams()
  const id = parseRecordId(classId)
  const go = useGo()
  const resource = useResource<TeacherClassDetail>(
    id ? endpoints.teacher.class(id) : null,
  )

  if (resource.status !== 'ready') {
    return <ResourceState emptyTitle="Detail kelas kosong" resource={resource} />
  }

  const classroom = resource.data
  const subjectNames = classroom.subjects
    .map((subject) => subject.subject_name)
    .join(' · ')

  return (
    <Page>
      <BackLink onClick={() => go(paths.teacher.classes)}>
        Kembali ke Kelas
      </BackLink>

      <PageHeader
        copy={`${subjectNames || 'Kelas'} · ${classroom.students.length} siswa`}
        eyebrow="KELAS YANG DIAJAR"
        title={classroom.name}
      />

      <div className="my-[13px] mb-[17px] flex items-center gap-[7px] rounded-lg border border-[#d5e2db] bg-[#edf4f0] p-[10px_12px] text-[9px] text-[#557165]">
        <Icon name="info" size={16} /> Kelas dan anggota dikelola oleh Admin.
        Halaman ini hanya untuk melihat data.
      </div>

      <section className="overflow-hidden rounded-[11px] border border-line bg-surface">
        <div className="flex items-center justify-between p-5">
          <div>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              DAFTAR SISWA
            </span>
            <h2 className="m-0 font-heading text-[17px]">
              {classroom.students.length} anggota kelas
            </h2>
          </div>
        </div>
        {classroom.students.length === 0 ? (
          <EmptyState
            description="Belum ada siswa yang terdaftar di kelas ini."
            title="Kelas belum memiliki siswa"
          />
        ) : (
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
                {classroom.students.map((student) => (
                  <tr key={student.id}>
                    <td>
                      <div className="flex items-center gap-2">
                        <Avatar>
                          {student.name
                            .split(' ')
                            .map((word) => word[0])
                            .join('')}
                        </Avatar>
                        <b className="text-[10px]">{student.name}</b>
                      </div>
                    </td>
                    <td>{student.email}</td>
                    <td>
                      <Badge tone={student.is_active ? 'green' : 'neutral'}>
                        {student.is_active ? 'Aktif' : 'Nonaktif'}
                      </Badge>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <section className="mt-[17px] overflow-hidden rounded-[11px] border border-line bg-surface">
        <div className="flex items-center justify-between p-5">
          <div>
            <span className="mb-[6px] block font-heading text-[9px] font-extrabold tracking-[0.13em] text-brand">
              DAFTAR TUGAS
            </span>
            <h2 className="m-0 font-heading text-[17px]">
              {classroom.assignments.length} tugas di kelas ini
            </h2>
          </div>
        </div>
        {classroom.assignments.length === 0 ? (
          <EmptyState
            description="Tugas yang Anda buat untuk kelas ini akan tampil di sini."
            icon="task"
            title="Belum ada tugas di kelas ini"
          />
        ) : (
          <AssignmentTable assignments={classroom.assignments} />
        )}
      </section>
    </Page>
  )
}
