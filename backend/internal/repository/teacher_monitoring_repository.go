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
			"s.id AS submission_id, s.assignment_id, a.title AS assignment_title, " +
				"c.name AS class_name, subj.name AS subject_name, " +
				"a.paste_high, a.paste_medium, " +
				"s.student_id, st.name AS student_name, u.email AS student_email, " +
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
			"ans.id AS answer_id, ans.question_id, q.order_no, q.prompt, q.type, " +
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
