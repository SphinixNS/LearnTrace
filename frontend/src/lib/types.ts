// Tipe bersama untuk data yang datang dari API LearnTrace.
// Nama field mengikuti kontrak API (snake_case), bukan data tiruan di app/data.ts.

/** Waktu selalu ISO 8601 dengan zona waktu, contoh 2026-11-10T23:59:00+07:00. */
export type ApiDate = string

export type Role = 'admin' | 'teacher' | 'student'

export type Paginated<T> = {
  items: T[]
  page: number
  limit: number
  total: number
}

// ---------------------------------------------------------------------------
// Pengguna, kelas, dan mapel
// ---------------------------------------------------------------------------

export type UserClass = {
  id: number
  name: string
}

export type User = {
  id: number
  email: string
  name: string
  role: Role
  is_active: boolean
  must_change_password: boolean
  class_id: number | null
  class_name: string | null
  subject_id: number | null
  subject_name: string | null
  classes: UserClass[]
}

export type UserSummary = Pick<User, 'id' | 'name' | 'email' | 'role' | 'is_active'>

export type ClassRoom = {
  id: number
  name: string
  student_count: number
  subject_count: number
}

export type ClassMember = {
  id: number
  student_id: number
  name: string
  email: string
  is_active: boolean
}

export type Subject = {
  id: number
  name: string
  teacher_count: number
  class_count: number
}

export type ClassSubject = {
  id: number
  class_id: number
  class_name: string
  subject_id: number
  subject_name: string
  teachers: UserSummary[]
}

// ---------------------------------------------------------------------------
// Tugas dan soal
// ---------------------------------------------------------------------------

export type AssignmentStatus = 'draft' | 'published' | 'closed'
export type QuestionType = 'essay' | 'code' | 'query' | 'short'

export type Assignment = {
  id: number
  title: string
  instructions: string | null
  class_id: number
  class_name: string
  subject_id: number
  subject_name: string
  status: AssignmentStatus
  due_at: ApiDate
  time_limit_minutes: number | null
  question_count: number
  created_by: number
  created_at: ApiDate
  updated_at: ApiDate
}

export type Question = {
  id: number
  assignment_id: number
  order: number
  type: QuestionType
  prompt: string
  weight: number
  language: string | null
  answer_key: string | null
  alternatives: string[]
}

export type AssignmentDetail = Assignment & {
  questions: Question[]
}

// ---------------------------------------------------------------------------
// Pengerjaan dan jawaban
// ---------------------------------------------------------------------------

export type SubmissionStatus =
  | 'not_started'
  | 'in_progress'
  | 'submitted'
  | 'graded'

export type Answer = {
  id: number
  submission_id: number
  question_id: number
  content: string
  score: number | null
  feedback: string | null
  updated_at: ApiDate
}

export type Submission = {
  id: number
  assignment_id: number
  student_id: number
  status: SubmissionStatus
  consent_at: ApiDate | null
  started_at: ApiDate | null
  submitted_at: ApiDate | null
  graded_at: ApiDate | null
  score: number | null
  feedback: string | null
}

export type SubmissionDetail = Submission & {
  assignment: Assignment
  student: UserSummary
  answers: Answer[]
}

// ---------------------------------------------------------------------------
// Aktivitas dan metrik
// ---------------------------------------------------------------------------

export type ActivityType =
  | 'type'
  | 'delete'
  | 'paste'
  | 'drop'
  | 'blur'
  | 'focus'
  | 'tab_hidden'
  | 'tab_visible'
  | 'session_start'
  | 'question_switch'
  | 'submit'

export type ActivityEvent = {
  id: number
  submission_id: number
  answer_id: number | null
  seq: number
  type: ActivityType
  client_offset_ms: number
  payload: Record<string, unknown> | null
  created_at: ApiDate
}

/** Bentuk yang dikirim klien saat mencatat aktivitas. */
export type ActivityEventInput = {
  seq: number
  type: ActivityType
  client_offset_ms: number
  answer_id?: number | null
  payload?: Record<string, unknown> | null
}

export type IndicatorLevel = 'rendah' | 'sedang' | 'tinggi'

export type SubmissionMetrics = {
  submission_id: number
  paste_ratio: number
  paste_level: IndicatorLevel
  leaves: number
  leave_level: IndicatorLevel
  similarity_ratio: number | null
  similarity_level: IndicatorLevel | null
  overall_level: IndicatorLevel
  duration_seconds: number
  typed_characters: number
  deleted_characters: number
}

// ---------------------------------------------------------------------------
// Jawaban ping
// ---------------------------------------------------------------------------

export type PingData = {
  status: string
}

// ---------------------------------------------------------------------------
// Autentikasi
// ---------------------------------------------------------------------------

export type LoginResponse = {
  token: string
  must_change_password: boolean
  user: UserSummary
}

export type ChangePasswordInput = {
  old_password: string
  new_password: string
  new_password_confirmation: string
}

// ---------------------------------------------------------------------------
// Dashboard
// ---------------------------------------------------------------------------

export type AdminDashboardData = {
  total_users: number
  total_teachers: number
  total_students: number
  total_classes: number
  total_subjects: number
  active_users: number
  inactive_users: number
  warnings: string[]
  recent_users: UserSummary[]
}

export type TeacherDashboardDeadline = {
  id: number
  title: string
  class_name: string
  due_at: ApiDate
  pending_submissions: number
}

export type TeacherDashboardData = {
  class_count: number
  assignment_count: number
  submitted_count: number
  graded_count: number
  pending_review_count: number
  nearest_deadlines: TeacherDashboardDeadline[]
}

export type StudentDashboardDeadline = {
  id: number
  title: string
  subject_name: string
  due_at: ApiDate
  status: SubmissionStatus
}

export type StudentDashboardData = {
  not_started_count: number
  in_progress_count: number
  submitted_count: number
  graded_count: number
  nearest_deadlines: StudentDashboardDeadline[]
}

// ---------------------------------------------------------------------------
// Linimasa dan Penilaian
// ---------------------------------------------------------------------------

export type TimelineItem = {
  at: ApiDate
  type: ActivityType
  label: string
  duration_ms: number
  answer_id: number | null
}

export type GradeAnswerInput = {
  answer_id: number
  score: number
  feedback?: string | null
}

export type GradeSubmissionInput = {
  answers: GradeAnswerInput[]
  general_feedback?: string | null
}

