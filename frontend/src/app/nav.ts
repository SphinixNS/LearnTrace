import { paths } from './paths'
import type { Role } from './types'

export type NavItem = { path: string; label: string; icon: string }

export const navByRole: Record<Role, NavItem[]> = {
  student: [
    { path: paths.student.dashboard, label: 'Dashboard', icon: 'home' },
    { path: paths.student.tasks, label: 'Tugas Saya', icon: 'task' },
    { path: paths.student.profile, label: 'Profil', icon: 'user' },
  ],
  teacher: [
    { path: paths.teacher.dashboard, label: 'Dashboard', icon: 'home' },
    { path: paths.teacher.classes, label: 'Kelas', icon: 'class' },
    { path: paths.teacher.tasks, label: 'Tugas', icon: 'task' },
    { path: paths.teacher.profile, label: 'Profil', icon: 'user' },
  ],
  admin: [
    { path: paths.admin.dashboard, label: 'Dashboard', icon: 'home' },
    { path: paths.admin.users, label: 'Pengguna', icon: 'user' },
    { path: paths.admin.classes, label: 'Kelas', icon: 'class' },
    { path: paths.admin.subjects, label: 'Mapel', icon: 'task' },
    { path: paths.admin.system, label: 'Pengaturan Sistem', icon: 'settings' },
    { path: paths.admin.audit, label: 'Log Audit', icon: 'clipboard' },
    { path: paths.admin.profile, label: 'Profil', icon: 'user' },
  ],
}

export const roleHome: Record<Role, string> = {
  student: paths.student.dashboard,
  teacher: paths.teacher.dashboard,
  admin: paths.admin.dashboard,
}

export const roleProfile: Record<Role, string> = {
  student: paths.student.profile,
  teacher: paths.teacher.profile,
  admin: paths.admin.profile,
}
