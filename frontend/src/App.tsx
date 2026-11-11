import { BrowserRouter, Navigate, Outlet, Route, Routes, useLocation } from 'react-router-dom'
import { roleHome } from './app/nav'
import { paths } from './app/paths'
import type { Role } from './app/types'
import { AppShell } from './components/layout/AppShell'
import { AuthProvider } from './context/AuthProvider'
import { useAuth } from './context/auth-context'
import { LoginPage } from './features/auth/LoginPage'
import { PasswordChangePage } from './features/auth/PasswordChangePage'
import { ProfilePage } from './features/shared/ProfilePage'
import {
  AccessDeniedPage,
  NotFoundPage,
  SessionEndedPage,
} from './features/shared/StatePage'
import { AssignmentDetailPage } from './features/student/AssignmentDetailPage'
import { ReadOnlyAssignmentPage } from './features/student/ReadOnlyAssignmentPage'
import { ResultPage } from './features/student/ResultPage'
import { StudentDashboardPage } from './features/student/StudentDashboardPage'
import { StudentTasksPage } from './features/student/StudentTasksPage'
import { SubmitSuccessPage } from './features/student/SubmitSuccessPage'
import { WorkspacePage } from './features/student/WorkspacePage'
import { ClassesPage } from './features/teacher/ClassesPage'
import { CreateAssignmentPage } from './features/teacher/CreateAssignmentPage'
import { MonitoringPage } from './features/teacher/MonitoringPage'
import { ReviewPage } from './features/teacher/ReviewPage'
import { TeacherAssignmentDetailPage } from './features/teacher/TeacherAssignmentDetailPage'
import { TeacherClassDetailPage } from './features/teacher/TeacherClassDetailPage'
import { TeacherDashboardPage } from './features/teacher/TeacherDashboardPage'
import { TeacherTasksPage } from './features/teacher/TeacherTasksPage'
import { AdminClassDetailPage } from './features/admin/AdminClassDetailPage'
import { AdminClassesPage } from './features/admin/AdminClassesPage'
import { AdminDashboardPage } from './features/admin/AdminDashboardPage'
import { AdminSubjectsPage } from './features/admin/AdminSubjectsPage'
import { AdminUsersPage } from './features/admin/AdminUsersPage'
import { AuditLogPage } from './features/admin/AuditLogPage'
import { SystemSettingsPage } from './features/admin/SystemSettingsPage'

function ShellGate() {
  const { status, role, mustChangePassword } = useAuth()
  if (status === 'loading') return <AuthLoading />
  if (status === 'anonymous') return <Navigate replace to={paths.login} />
  if (!role) return <Navigate replace to={paths.login} />
  if (mustChangePassword) return <Navigate replace to={paths.password} />
  return <AppShell />
}

function RoleOnly({ role }: { role: Role }) {
  const { status, role: current, mustChangePassword } = useAuth()
  if (status === 'loading') return <AuthLoading />
  if (status === 'anonymous') return <Navigate replace to={paths.login} />
  if (!current) return <Navigate replace to={paths.login} />
  if (mustChangePassword) return <Navigate replace to={paths.password} />
  if (current !== role) return <Navigate replace to={paths.accessDenied} />
  return <Outlet />
}

function RootRedirect() {
  const { status, role, mustChangePassword } = useAuth()
  if (status === 'loading') return <AuthLoading />
  if (status === 'anonymous') return <Navigate replace to={paths.login} />
  if (!role) return <Navigate replace to={paths.login} />
  if (mustChangePassword) return <Navigate replace to={paths.password} />
  return <Navigate replace to={roleHome[role]} />
}

function PasswordChangeGate() {
  const { status, role, mustChangePassword } = useAuth()
  const location = useLocation()
  const fromProfile =
    (location.state as { fromProfile?: boolean } | null)?.fromProfile === true
  if (status === 'loading') return <AuthLoading />
  if (status === 'anonymous' || !role) return <Navigate replace to={paths.login} />
  if (!mustChangePassword && !fromProfile) {
    return <Navigate replace to={roleHome[role]} />
  }
  return <PasswordChangePage />
}

function AuthLoading() {
  return (
    <div className="flex min-h-screen items-center justify-center text-sm text-muted" role="status">
      Memuat sesi...
    </div>
  )
}

function AppRoutes() {
  return (
    <>
      <Routes>
        <Route element={<LoginPage />} path={paths.login} />
        <Route element={<PasswordChangeGate />} path={paths.password} />

        <Route element={<ShellGate />}>
          <Route element={<RoleOnly role="student" />}>
            <Route element={<StudentDashboardPage />} path={paths.student.dashboard} />
            <Route element={<StudentTasksPage />} path={paths.student.tasks} />
            <Route
              element={<AssignmentDetailPage />}
              path={paths.student.assignmentPattern}
            />
            <Route
              element={<ReadOnlyAssignmentPage />}
              path={paths.student.submittedPattern}
            />
            <Route
              element={<ReadOnlyAssignmentPage closed />}
              path={paths.student.closedPattern}
            />
            <Route element={<ResultPage />} path={paths.student.resultPattern} />
            <Route element={<ProfilePage />} path={paths.student.profile} />
          </Route>

          <Route element={<RoleOnly role="teacher" />}>
            <Route element={<TeacherDashboardPage />} path={paths.teacher.dashboard} />
            <Route element={<TeacherTasksPage />} path={paths.teacher.tasks} />
            <Route element={<ClassesPage />} path={paths.teacher.classes} />
            <Route
              element={<TeacherClassDetailPage />}
              path={paths.teacher.classDetailPattern}
            />
            <Route element={<MonitoringPage />} path={paths.teacher.monitoringPattern} />
            <Route element={<ReviewPage />} path={paths.teacher.reviewPattern} />
            <Route
              element={<TeacherAssignmentDetailPage />}
              path={paths.teacher.taskDetailPattern}
            />
            <Route element={<CreateAssignmentPage />} path={paths.teacher.create} />
            <Route
              element={<CreateAssignmentPage mode="edit" />}
              path={paths.teacher.editPattern}
            />
            <Route element={<ProfilePage />} path={paths.teacher.profile} />
          </Route>

          <Route element={<RoleOnly role="admin" />}>
            <Route element={<AdminDashboardPage />} path={paths.admin.dashboard} />
            <Route element={<AdminUsersPage />} path={paths.admin.users} />
            <Route element={<AdminClassesPage />} path={paths.admin.classes} />
            <Route
              element={<AdminClassDetailPage />}
              path={paths.admin.classDetailPattern}
            />
            <Route element={<AdminSubjectsPage />} path={paths.admin.subjects} />
            <Route element={<SystemSettingsPage />} path={paths.admin.system} />
            <Route element={<AuditLogPage />} path={paths.admin.audit} />
            <Route element={<ProfilePage />} path={paths.admin.profile} />
          </Route>
        </Route>

        <Route element={<RoleOnly role="student" />}>
          <Route element={<WorkspacePage />} path={paths.student.workspacePattern} />
          <Route element={<SubmitSuccessPage />} path={paths.student.successPattern} />
        </Route>

        <Route element={<AccessDeniedPage />} path={paths.accessDenied} />
        <Route element={<NotFoundPage />} path={paths.notFound} />
        <Route element={<SessionEndedPage />} path={paths.sessionEnded} />
        <Route element={<RootRedirect />} path="/" />
        <Route element={<NotFoundPage />} path="*" />
      </Routes>
    </>
  )
}

export default function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <AppRoutes />
      </BrowserRouter>
    </AuthProvider>
  )
}
