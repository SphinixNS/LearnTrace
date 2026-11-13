// Path rute terpusat untuk seluruh halaman.
type RecordId = number | string

const recordPath = (base: string, id: RecordId) =>
  `${base}/${encodeURIComponent(String(id))}`

export const paths = {
  login: '/login',
  password: '/ganti-password',
  accessDenied: '/403',
  notFound: '/404',
  sessionEnded: '/sesi-berakhir',
  student: {
    dashboard: '/siswa/dashboard',
    tasks: '/siswa/tugas',
    assignmentPattern: '/siswa/tugas/:assignmentId',
    assignment: (id: RecordId) => recordPath('/siswa/tugas', id),
    submittedPattern: '/siswa/tugas/:assignmentId/terkirim',
    submitted: (id: RecordId) =>
      `${recordPath('/siswa/tugas', id)}/terkirim`,
    closedPattern: '/siswa/tugas/:assignmentId/ditutup',
    closed: (id: RecordId) => `${recordPath('/siswa/tugas', id)}/ditutup`,
    resultPattern: '/siswa/hasil/:submissionId',
    result: (id: RecordId) => recordPath('/siswa/hasil', id),
    workspacePattern: '/siswa/workspace/:submissionId',
    workspace: (id: RecordId) => recordPath('/siswa/workspace', id),
    successPattern: '/siswa/sukses/:assignmentId',
    success: (id: RecordId) => recordPath('/siswa/sukses', id),
    profile: '/siswa/profil',
  },
  teacher: {
    dashboard: '/guru/dashboard',
    classes: '/guru/kelas',
    classDetailPattern: '/guru/kelas/:classId',
    classDetail: (id: RecordId) => recordPath('/guru/kelas', id),
    tasks: '/guru/tugas',
    taskDetailPattern: '/guru/tugas/:assignmentId',
    taskDetail: (id: RecordId) => recordPath('/guru/tugas', id),
    create: '/guru/tugas/baru',
    editPattern: '/guru/tugas/:assignmentId/edit',
    edit: (id: RecordId) => `${recordPath('/guru/tugas', id)}/edit`,
    monitoringPattern: '/guru/monitoring/:assignmentId',
    monitoring: (id: RecordId) => recordPath('/guru/monitoring', id),
    reviewPattern: '/guru/review/:submissionId',
    review: (id: RecordId) => recordPath('/guru/review', id),
    profile: '/guru/profil',
  },
  admin: {
    dashboard: '/admin/dashboard',
    users: '/admin/pengguna',
    classes: '/admin/kelas',
    classDetailPattern: '/admin/kelas/:classId',
    classDetail: (id: RecordId) => recordPath('/admin/kelas', id),
    subjects: '/admin/mapel',
    system: '/admin/pengaturan-sistem',
    audit: '/admin/log-audit',
    profile: '/admin/profil',
  },
} as const

export function parseRecordId(value: string | undefined): number | null {
  if (!value || !/^[1-9]\d*$/.test(value)) return null
  const id = Number(value)
  return Number.isSafeInteger(id) ? id : null
}
