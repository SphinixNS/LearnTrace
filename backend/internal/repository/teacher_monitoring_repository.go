package repository

import (
	"time"

	"backend/internal/model"

	"gorm.io/gorm"
)

// AssignmentSubmissionRow adalah satu baris tabel monitoring satu tugas.
// Metrik tidak diambil dari sini karena dihitung dari ActivityEvent.
// SubmissionID bernilai nil untuk siswa kelas yang belum mulai mengerjakan,
// sehingga statusnya `not_started` dan belum punya baris Submission.
type AssignmentSubmissionRow struct {
	SubmissionID *int64
	StudentID    int64
	StudentName  string
	Status       string
	StartedAt    *time.Time
	SubmittedAt  *time.Time
	TotalScore   *float64
	GradedAt     *time.Time
}

// TeacherSubmissionAnswerRow adalah satu jawaban pada detail pengerjaan guru.
type TeacherSubmissionAnswerRow struct {
	AnswerID   int64
	QuestionID int64
	OrderNo    int
	Prompt     string
	Type       string
	Weight     float64
	Content    *string
	Score      *float64
	Feedback   *string
	AutoGraded bool
}

// TeacherSubmissionRow adalah pengerjaan beserta siswa, tugas, dan jawabannya.
// Ambang paste ikut diambil supaya level bisa dihitung dari aturan tugas.
type TeacherSubmissionRow struct {
	SubmissionID    int64
	AssignmentID    int64
	AssignmentTitle string
	ClassName       string
	SubjectName     string
	PasteHigh       float64
	PasteMedium     float64
	StudentID       int64
	StudentName     string
	StudentEmail    string
	Status          string
	StartedAt       *time.Time
	SubmittedAt     *time.Time
	GradedAt        *time.Time
	TotalScore      *float64
	GeneralFeedback *string
	// Answers diisi manual lewat query terpisah, bukan relasi GORM.
	Answers []TeacherSubmissionAnswerRow `gorm:"-"`
}

// ListAssignmentSubmissions mengambil tabel monitoring satu tugas untuk semua
// siswa di kelas tugas tersebut. Siswa yang belum mulai tetap muncul dengan
// status `not_started` dan SubmissionID nil, supaya guru melihat seluruh kelas
// dan hitungan "belum mulai" benar. Pemilik tugas diperiksa service sebelum
// metode ini dipanggil.
func (r *gormTeacherRepository) ListAssignmentSubmissions(assignmentID, classID int64, statusFilter *string, search string, page, limit int) ([]AssignmentSubmissionRow, int64, error) {
	base := func() *gorm.DB {
		return r.db.Table("`ClassStudent` AS cs").
			Joins("JOIN `Student` AS st ON st.id = cs.student_id").
			Joins("JOIN `User` AS u ON u.id = st.user_id").
			Joins("LEFT JOIN `Submission` AS s ON s.student_id = cs.student_id AND s.assignment_id = ?", assignmentID).
			Where("cs.class_id = ?", classID)
	}

	applyFilters := func(query *gorm.DB) *gorm.DB {
		// Status siswa yang belum mulai tidak punya baris Submission.
		if statusFilter != nil && *statusFilter != "" {
			query = query.Where("COALESCE(s.status, 'not_started') = ?", *statusFilter)
		}
		if search != "" {
			like := "%" + search + "%"
			query = query.Where("(st.name LIKE ? OR u.email LIKE ?)", like, like)
		}
		return query
	}

	var total int64
	if err := applyFilters(base()).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []AssignmentSubmissionRow
	err := applyFilters(base()).
		Select(
			"s.id AS submission_id, st.id AS student_id, st.name AS student_name, " +
				"COALESCE(s.status, 'not_started') AS status, " +
				"s.started_at, s.submitted_at, s.total_score, s.graded_at",
		).
		Order("st.name ASC, st.id ASC").
		Offset((page - 1) * limit).
		Limit(limit).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// FindTeacherSubmission mengambil satu pengerjaan beserta siswa, tugas, dan
// seluruh jawabannya. Pemeriksaan pemilik tugas dilakukan service.
func (r *gormTeacherRepository) FindTeacherSubmission(submissionID int64) (*TeacherSubmissionRow, error) {
	var row TeacherSubmissionRow
	err := r.db.Table("`Submission` AS s").
		Select(
			"s.id AS submission_id, s.assignment_id, a.title AS assignment_title, "+
				"c.name AS class_name, subj.name AS subject_name, "+
				"a.paste_high, a.paste_medium, "+
				"s.student_id, st.name AS student_name, u.email AS student_email, "+
				"s.status, s.started_at, s.submitted_at, s.graded_at, s.total_score, s.general_feedback",
		).
		Joins("JOIN `Assignment` AS a ON a.id = s.assignment_id").
		Joins("JOIN `ClassSubject` AS cs ON cs.id = a.class_subject_id").
		Joins("JOIN `Class` AS c ON c.id = cs.class_id").
		Joins("JOIN `Subject` AS subj ON subj.id = cs.subject_id").
		Joins("JOIN `Student` AS st ON st.id = s.student_id").
		Joins("JOIN `User` AS u ON u.id = st.user_id").
		Where("s.id = ?", submissionID).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.SubmissionID == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	var answers []TeacherSubmissionAnswerRow
	err = r.db.Table("`Answer` AS ans").
		Select(
			"ans.id AS answer_id, ans.question_id, q.order_no, q.prompt, q.type, "+
				"q.weight, ans.content, ans.score, ans.feedback, ans.auto_graded",
		).
		Joins("JOIN `Question` AS q ON q.id = ans.question_id").
		Where("ans.submission_id = ?", submissionID).
		Order("q.order_no ASC").
		Scan(&answers).Error
	if err != nil {
		return nil, err
	}
	row.Answers = answers

	return &row, nil
}

// ExportSubmissionRow adalah satu baris ekspor CSV nilai satu tugas (BE-18).
// Hanya siswa yang sudah mengumpulkan (submitted) atau dinilai (graded) yang
// ikut diekspor; siswa belum mulai atau masih mengerjakan tidak muncul.
type ExportSubmissionRow struct {
	SubmissionID    int64
	StudentName     string
	StudentEmail    string
	Status          string
	TotalScore      *float64
	GeneralFeedback *string
	SubmittedAt     *time.Time
}

// ListAssignmentExportRows mengambil seluruh pengerjaan satu tugas yang sudah
// dikumpulkan atau dinilai, beserta identitas siswanya, untuk diekspor CSV.
// Pemilik tugas diperiksa service sebelum metode ini dipanggil.
func (r *gormTeacherRepository) ListAssignmentExportRows(assignmentID int64) ([]ExportSubmissionRow, error) {
	var rows []ExportSubmissionRow
	err := r.db.Table("`Submission` AS s").
		Select(
			"s.id AS submission_id, st.name AS student_name, u.email AS student_email, "+
				"s.status, s.total_score, s.general_feedback, s.submitted_at",
		).
		Joins("JOIN `Student` AS st ON st.id = s.student_id").
		Joins("JOIN `User` AS u ON u.id = st.user_id").
		Where("s.assignment_id = ? AND s.status IN ('submitted', 'graded')", assignmentID).
		Order("st.name ASC, st.id ASC").
		Scan(&rows).Error
	return rows, err
}

// ListSubmissionMetricEvents mengambil seluruh ActivityEvent milik beberapa
// pengerjaan sekaligus, dikelompokkan per submission dan diurutkan per seq.
func (r *gormTeacherRepository) ListSubmissionMetricEvents(submissionIDs []int64) (map[int64][]model.ActivityEvent, error) {
	result := make(map[int64][]model.ActivityEvent, len(submissionIDs))
	if len(submissionIDs) == 0 {
		return result, nil
	}

	var events []model.ActivityEvent
	err := r.db.
		Where("submission_id IN ?", submissionIDs).
		Order("submission_id ASC, seq ASC").
		Find(&events).Error
	if err != nil {
		return nil, err
	}
	for _, event := range events {
		result[event.SubmissionID] = append(result[event.SubmissionID], event)
	}
	return result, nil
}

// timelineEventTypes adalah jenis event yang muncul pada linimasa pengerjaan.
// Harus tetap sinkron dengan switch di service GetSubmissionTimeline.
var timelineEventTypes = []string{
	"session_start", "question_switch", "tab_hidden", "tab_visible", "blur", "focus", "submit",
}

// ListTimelineEvents mengambil event linimasa satu pengerjaan tanpa payload.
// Payload ActivityEvent bisa besar, padahal linimasa hanya butuh jenis event,
// jawabannya, dan waktunya.
func (r *gormTeacherRepository) ListTimelineEvents(submissionID int64) ([]model.ActivityEvent, error) {
	var events []model.ActivityEvent
	err := r.db.
		Select("seq", "type", "answer_id", "client_offset_ms", "created_at").
		Where("submission_id = ? AND type IN ?", submissionID, timelineEventTypes).
		Order("submission_id ASC, seq ASC").
		Find(&events).Error
	return events, err
}

// TeacherSubmissionReplayAnswerRow adalah identitas jawaban untuk replay,
// tanpa prompt, isi jawaban, dan nilai.
type TeacherSubmissionReplayAnswerRow struct {
	AnswerID   int64
	QuestionID int64
	Type       string
}

// TeacherSubmissionReplayRow adalah data ringkas pengerjaan untuk replay.
// Isi jawaban (content) sengaja tidak diambil karena replay hanya membaca
// ActivityEvent; kolom itu bisa mencapai 100KB per jawaban.
type TeacherSubmissionReplayRow struct {
	SubmissionID int64
	Status       string
	StartedAt    *time.Time
	SubmittedAt  *time.Time
	// Answers hanya identitas jawaban, diurutkan per urutan soal.
	Answers []TeacherSubmissionReplayAnswerRow `gorm:"-"`
}

// FindTeacherSubmissionForReplay mengambil data ringkas pengerjaan untuk
// replay. Pemilik tugas diperiksa di sini dengan predikat yang sama dengan
// CheckAssignmentOwnership; pengerjaan milik guru lain dikembalikan
// ErrTeacherSubmissionForbidden.
func (r *gormTeacherRepository) FindTeacherSubmissionForReplay(teacherID, submissionID int64) (*TeacherSubmissionReplayRow, error) {
	var row TeacherSubmissionReplayRow
	err := r.db.Table("`Submission` AS s").
		Select("s.id AS submission_id, s.status, s.started_at, s.submitted_at").
		Where("s.id = ?", submissionID).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.SubmissionID == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	var ownershipCount int64
	if err := r.db.Table("`Assignment` AS a").
		Joins("JOIN `ClassSubject` AS cs ON cs.id = a.class_subject_id").
		Joins("JOIN `Submission` AS s ON s.assignment_id = a.id").
		Where("s.id = ? AND cs.teacher_id = ?", submissionID, teacherID).
		Count(&ownershipCount).Error; err != nil {
		return nil, err
	}
	if ownershipCount == 0 {
		return nil, ErrTeacherSubmissionForbidden
	}

	var answers []TeacherSubmissionReplayAnswerRow
	err = r.db.Table("`Answer` AS ans").
		Select("ans.id AS answer_id, ans.question_id, q.type").
		Joins("JOIN `Question` AS q ON q.id = ans.question_id").
		Where("ans.submission_id = ?", submissionID).
		Order("q.order_no ASC").
		Scan(&answers).Error
	if err != nil {
		return nil, err
	}
	row.Answers = answers

	return &row, nil
}

// ListSubmissionReplayEvents mengambil event replay satu pengerjaan dalam
// urutan seq. Hanya jawaban pada answerIDFilter yang diambil; event sesi dengan
// answer_id NULL ikut hanya kalau includeSessionEvents true. Satu baris
// tambahan diambil untuk mengetahui apakah masih ada halaman berikutnya.
func (r *gormTeacherRepository) ListSubmissionReplayEvents(submissionID int64, answerIDFilter []int64, includeSessionEvents bool, afterSeq, limit int) ([]model.ActivityEvent, bool, error) {
	// Defensive guard: kombinasi ini tidak dipakai service saat ini, tapi
	// tanpa guard query akan mengambil event sesi pada filter kosong.
	if !includeSessionEvents && len(answerIDFilter) == 0 {
		return []model.ActivityEvent{}, false, nil
	}

	query := r.db.Where("submission_id = ? AND seq > ?", submissionID, afterSeq)
	if len(answerIDFilter) == 0 {
		query = query.Where("answer_id IS NULL")
	} else if includeSessionEvents {
		// Tanda kurung wajib: tanpa itu OR bisa lolos dari filter submission.
		query = query.Where("(answer_id IN ? OR answer_id IS NULL)", answerIDFilter)
	} else {
		query = query.Where("answer_id IN ?", answerIDFilter)
	}

	var events []model.ActivityEvent
	if err := query.Order("seq ASC").Limit(limit + 1).Find(&events).Error; err != nil {
		return nil, false, err
	}

	hasMore := len(events) > limit
	if hasMore {
		events = events[:limit]
	}
	return events, hasMore, nil
}

// SumAnswerContentLengths menjumlahkan karakter isi jawaban per pengerjaan.
// CHAR_LENGTH dipakai agar teks multibyte dihitung sebagai karakter.
func (r *gormTeacherRepository) SumAnswerContentLengths(submissionIDs []int64) (map[int64]int, error) {
	result := make(map[int64]int, len(submissionIDs))
	if len(submissionIDs) == 0 {
		return result, nil
	}

	var rows []struct {
		SubmissionID int64
		Chars        int
	}
	err := r.db.Table("`Answer`").
		Select("submission_id, COALESCE(SUM(CHAR_LENGTH(COALESCE(content, ''))), 0) AS chars").
		Where("submission_id IN ?", submissionIDs).
		Group("submission_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.SubmissionID] = row.Chars
	}
	return result, nil
}

