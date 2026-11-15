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

export type AdminUserRole = 'teacher' | 'student'

export type AdminUserListItem = {
  id: number
  student_id: number | null
  name: string
  email: string
  role: AdminUserRole
  is_active: boolean
  must_change_password: boolean
  class_id: number | null
  class_name: string | null
  subject_id: number | null
  subject_name: string | null
}

export type AdminUserOption = {
  id: number
  name: string
}

export type AdminUserOptions = {
  classes: AdminUserOption[]
  subjects: AdminUserOption[]
}

export type CreateAdminUserInput = {
  name: string
  email: string
  password: string
  role: AdminUserRole
  class_id: number | null
  subject_id: number | null
}

export type UpdateAdminUserInput = {
  name: string
  email: string
  class_id: number | null
  subject_id: number | null
}

export type ResetAdminPasswordResponse = {
  temporary_password: string
  must_change_password: boolean
}

export type ImportFailedRow = {
  row: number
  email: string
  reason: string
}

export type ImportTemporaryPassword = {
  name: string
  email: string
  temporary_password: string
}

export type ImportUsersResult = {
  created_count: number
  failed_rows: ImportFailedRow[]
  temporary_passwords: ImportTemporaryPassword[]
}

export type ImportClassStudentsResult = {
  added_count: number
  failed_rows: ImportFailedRow[]
}

export type ClassRoom = {
  id: number
  name: string
  student_count: number
  subject_count: number
}

export type ClassMember = {
  id: number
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
  order_no: number
  type: QuestionType
  prompt: string
  weight: number
  language: string | null
  answer_key: string | null
  alt_keywords: string[]
}

export type AssignmentDetail = Assignment & {
  questions: Question[]
}

export type ApiQuestion = {
  id: number
  order_no: number
  type: QuestionType
  prompt: string
  weight: number
  language: string | null
}

export type StudentAssignmentDetail = {
  id: number
  title: string
  instructions: string | null
  class_name?: string
  subject_name?: string
  due_at: ApiDate
  time_limit_minutes: number | null
  status: AssignmentStatus
  submission_status: SubmissionStatus | null
  submission_id: number | null
  consent_at: ApiDate | null
  recording_notice: string
  questions: ApiQuestion[]
}

export type StudentAssignmentListItem = {
  id: number
  title: string
  subject_id: number
  subject_name: string
  class_name: string
  due_at: ApiDate
  status: SubmissionStatus | 'closed'
  assignment_status: AssignmentStatus
  question_count: number
  score?: number
}

export type StudentAssignmentListResponse = Paginated<StudentAssignmentListItem> & {
  subject_options: Array<{ id: number; name: string }>
}

export type StudentWorkspaceQuestion = {
  answer_id: number
  question_id: number
  type: QuestionType
  prompt: string
  language: string | null
  weight: number
  content: string
}

export type StudentWorkspace = {
  submission_id: number
  assignment_id: number
  title: string
  status: SubmissionStatus
  started_at: ApiDate
  expires_at: ApiDate | null
  remaining_seconds: number
  questions: StudentWorkspaceQuestion[]
}

export type StudentSaveAnswerResponse = {
  answer_id: number
  saved_at: ApiDate
  length: number
}

export type StudentSubmissionSubmitResponse = {
  submission_id: number
  status: SubmissionStatus
  submitted_at: ApiDate
  total_score: number
  auto_graded_count: number
}

export type StudentSubmissionDetail = Submission & {
  assignment: Assignment
  answers: Answer[]
}

export type StudentResultAnswer = {
  question_id: number
  prompt: string
  type: QuestionType
  weight: number
  content: string
  score: number | null
  feedback: string | null
  auto_graded: boolean
}

export type StudentResult = {
  submission_id: number
  status: SubmissionStatus
  total_score: number | null
  general_feedback: string | null
  graded_at: ApiDate | null
  answers: StudentResultAnswer[]
}

export type TeacherClassSubject = {
  class_subject_id: number
  subject_id: number
  subject_name: string
}

export type TeacherClassAssignment = {
  id: number
  title: string
  status: AssignmentStatus
  due_at: ApiDate
}

export type TeacherClassListItem = {
  id: number
  name: string
  subject_id: number
  subject_name: string
  student_count: number
  assignment_count: number
}

export type TeacherClassListResponse = {
  items: TeacherClassListItem[]
}

export type TeacherClassDetail = {
  id: number
  name: string
  subjects: TeacherClassSubject[]
  students: ClassMember[]
  assignments: TeacherClassAssignment[]
}

export type AdminClassSubject = {
  class_subject_id: number
  subject_id: number
  subject_name: string
  teacher_id: number
  teacher_name: string
}

export type AdminClassDetail = {
  id: number
  name: string
  students: ClassMember[]
  subjects: AdminClassSubject[]
}

export type AdminSubjectOption = {
  id: number
  name: string
}

export type AdminTeacherOption = {
  id: number
  name: string
  subject_id: number | null
  subject_name: string | null
  class_count: number
}

export type AdminTeacherOptions = {
  teachers: AdminTeacherOption[]
}

export type AdminClassSubjectLink = {
  id: number
  class_id: number
  class_name: string
  subject_id: number
  subject_name: string
  teacher_id: number
  teacher_name: string
}

export type TeacherAssignmentDetail = AssignmentDetail & {
  ai_reference_enabled: boolean
  paste_high: number
  paste_medium: number
  submissions: Array<{
    submission_id: number
    student_id: number
    student_name: string
    status: SubmissionStatus
    total_score: number | null
  }>
}

export type TeacherAssignmentListItem = {
  id: number
  title: string
  class_id: number
  class_name: string
  subject_name: string
  status: AssignmentStatus
  due_at: ApiDate
  question_count: number
  submission_count: number
  graded_count: number
}

export type TeacherSubmissionRow = {
  // null berarti siswa kelas ini belum mulai mengerjakan (status not_started).
  submission_id: number | null
  student_id: number
  student_name: string
  status: SubmissionStatus
  started_at: ApiDate | null
  submitted_at: ApiDate | null
  total_score: number | null
  paste_ratio: number
  paste_count: number
  typing_cpm: number
  tab_leaves: number
  level: IndicatorLevel
  graded_at: ApiDate | null
}

export type TeacherReviewAnswer = {
  answer_id: number
  question_id: number
  prompt: string
  type: QuestionType
  weight: number
  content: string
  score: number | null
  feedback: string | null
  auto_graded: boolean
}

export type TeacherReviewMetrics = {
  paste_ratio: number
  paste_count: number
  typing_cpm: number
  tab_leaves: number
}

export type TeacherSubmissionDetail = {
  submission_id: number
  assignment_id: number
  student: { id: number; name: string; email?: string }
  assignment: Pick<Assignment, 'id' | 'title' | 'class_name' | 'subject_name'>
  status: SubmissionStatus
  submitted_at: ApiDate | null
  total_score: number | null
  general_feedback: string | null
  answers: TeacherReviewAnswer[]
  metrics: TeacherReviewMetrics
  level: IndicatorLevel
  level_reason: string
}

export type TeacherSimilarityItem = {
  result_id: number
  question_id: number
  question_prompt: string
  student_a: { id: number; name: string }
  student_b: { id: number; name: string }
  answer_id_a: number
  answer_id_b: number
  score: number
  level: string
  paste_identical: boolean
  matched_parts: Array<{ text: string }>
}

export type TeacherSimilarityListResponse = {
  items: TeacherSimilarityItem[]
  total: number
  page: number
  limit: number
}

export type TeacherAnswerSummary = {
  answer_id: number
  level: string
  summary: string
  evidence: Array<{
    label: string
    type: string
    seq: number
    offset_ms: number
  }>
  source: string
  created_at: ApiDate
}

export type AIReference = {
  provider: string
  model: string
  status: 'success' | 'failed'
  error_message: string | null
  content: string | null
}

export type AIReferenceQuestion = {
  question_id: number
  prompt: string
  type: QuestionType
  references: AIReference[]
  generated_at: ApiDate | null
}

export type AIReferenceListResponse = {
  items: AIReferenceQuestion[]
  info?: string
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
// Pengaturan Sistem
// ---------------------------------------------------------------------------

export type SystemSettings = {
  ai_base_url: string
  ai_api_key_set: boolean
  ai_api_key_masked: string
  ai_models: string[]
  similarity_high: number
  similarity_medium: number
  paste_high: number
  paste_medium: number
  updated_at: ApiDate | null
  updated_by_name: string
}

export type UpdateSystemSettingsInput = {
  ai_base_url: string
  /** Kosong berarti API key lama tetap dipakai. */
  ai_api_key?: string
  ai_models: string[]
  similarity_high: number
  similarity_medium: number
  paste_high: number
  paste_medium: number
}

export type SystemSettingsTestResult = {
  ok: boolean
  latency_ms: number
  message: string
}

// ---------------------------------------------------------------------------
// Log Audit
// ---------------------------------------------------------------------------

export type AuditLogItem = {
  id: number
  at: ApiDate
  actor_user_id: number | null
  actor_email: string
  actor_role: string | null
  action: string
  target_type: string | null
  target_id: number | null
  detail: unknown
}

export type AuditLogListResponse = {
  items: AuditLogItem[]
  total: number
  page: number
  limit: number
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

export type TeacherSubmissionReplayEvent = {
  seq: number
  type: ActivityType
  answer_id: number | null
  client_offset_ms: number
  payload: unknown
  created_at: ApiDate
}

export type TeacherSubmissionReplayResponse = {
  submission_id: number
  answers: Array<{ answer_id: number; question_id: number; type: QuestionType }>
  events: TeacherSubmissionReplayEvent[]
  has_more: boolean
  replay_unavailable: boolean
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
  user: Pick<User, 'id' | 'name' | 'email' | 'role'>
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
  warnings: AdminDashboardWarning[]
  recent_users: AdminRecentUser[]
}

export type AdminDashboardWarning = {
  code: 'STUDENTS_WITHOUT_CLASS' | 'TEACHERS_WITHOUT_SUBJECT' | 'CLASSES_WITHOUT_SUBJECT' | string
  message: string
}

export type AdminRecentUser = {
  id: number
  name: string
  role: Role
  created_at: ApiDate
}

export type TeacherDashboardDeadline = {
  assignment_id: number
  title: string
  class_name: string
  due_at: ApiDate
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
  assignment_id: number
  title: string
  subject_name: string
  due_at: ApiDate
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

export type TeacherAISuggestionAnswer = {
  answer_id: number
  question_id: number
  question_prompt: string
  type: QuestionType
  weight: number
  suggested_score: number
  suggested_feedback: string | null
}

export type TeacherAISuggestionResponse = {
  suggestions: TeacherAISuggestionAnswer[]
  general_feedback_suggestion: string | null
  model_used: string
  created_at: ApiDate
}

export type TeacherAIExplanationIssue = {
  description: string
  line?: number
}

export type TeacherAIExplanationResponse = {
  answer_id: number
  question_id: number
  explanation: string
  issues: TeacherAIExplanationIssue[]
  summary: string
  model_used: string
  created_at: ApiDate
}

export type TeacherMisconceptionSummary = {
  question_id: number
  answers_count: number
  summary: string
  patterns: Array<{ pattern: string; rough_share?: number | null }>
  suggestion: string
  anonymized: boolean
  model_used: string
  created_at: ApiDate
}
