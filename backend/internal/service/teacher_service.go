package service

import (
	"encoding/json"
	"errors"
	"time"

	"backend/internal/dto"
	"backend/internal/model"
	"backend/internal/repository"
)

var (
	// ErrTeacherProfileNotFound dikembalikan saat akun berperan guru belum
	// punya profil Teacher, sehingga tidak ada data yang bisa ditampilkan.
	ErrTeacherProfileNotFound = errors.New("akun ini tidak memiliki profil guru")

	// ErrTeacherNotInClass dikembalikan saat guru membuka kelas yang bukan
	// diajarnya.
	ErrTeacherNotInClass = errors.New("anda tidak mengajar kelas ini")

	// BE-08 errors
	ErrClassNotTaughtByYou   = errors.New("anda tidak mengajar kelas tersebut")
	ErrAssignmentNotEditable = errors.New("tugas sudah terbit dan tidak bisa diubah")
	ErrInvalidQuestionType   = errors.New("jenis soal tidak valid")
	ErrLanguageRequired      = errors.New("soal code/query harus memilih bahasa")
	ErrAnswerKeyRequired     = errors.New("soal short harus memiliki answer_key")
	ErrInvalidWeight         = errors.New("bobot soal harus lebih besar dari 0")
	ErrDuplicateOrderNo      = errors.New("nomor urut soal tidak boleh duplikat")
	ErrOrderNoNotSequential  = errors.New("nomor urut soal harus berurutan")
	ErrPasteThresholdInvalid = errors.New("paste_high harus lebih besar dari paste_medium")
	ErrAssignmentForbidden   = errors.New("tugas bukan milik anda")

	// BE-09 errors
	ErrAssignmentNotPublishable   = errors.New("tugas tidak memenuhi syarat terbit")
	ErrNoQuestions                = errors.New("tugas belum memiliki soal")
	ErrDeadlineInPast             = errors.New("tenggat waktu sudah lewat")
	ErrAssignmentAlreadyPublished = errors.New("tugas sudah diterbitkan")
	ErrAssignmentAlreadyClosed    = errors.New("tugas sudah ditutup")

	// BE-15 errors
	ErrTeacherSubmissionForbidden    = errors.New("pengerjaan ini bukan bagian dari tugas anda")
	ErrInvalidSubmissionStatusFilter = errors.New("status filter tidak valid")

	// BE-16 errors
	ErrTeacherAnswerNotFound      = errors.New("jawaban tidak ditemukan dalam pengerjaan ini")
	ErrReplayQuestionNotSupported = errors.New("replay hanya tersedia untuk soal essay, code, dan query")
	ErrInvalidReplayCursor        = errors.New("after_seq dan limit harus berupa angka yang valid")

	// BE-17 errors
	ErrInvalidScore            = errors.New("nilai harus berupa angka nol atau lebih")
	ErrScoreExceedsWeight      = errors.New("nilai tidak boleh melebihi bobot soal")
	ErrAnswerNotInSubmission   = errors.New("jawaban bukan bagian dari pengerjaan ini")
	ErrDuplicateAnswer         = errors.New("answer_id tidak boleh duplikat")
	ErrSubmissionNotSubmitted  = errors.New("pengerjaan belum dikumpulkan")
	ErrSubmissionAlreadyGraded = errors.New("pengerjaan sudah dinilai; simpan ulang lewat penilaian manual")
	ErrGradeAnswersRequired    = errors.New("minimal satu jawaban harus dinilai")
)

// TeacherDeadlineItem adalah satu baris nearest_deadlines di dashboard guru.
type TeacherDeadlineItem struct {
	AssignmentID int64     `json:"assignment_id"`
	Title        string    `json:"title"`
	ClassName    string    `json:"class_name"`
	DueAt        time.Time `json:"due_at"`
}

// TeacherDashboardResponse adalah isi data GET /api/v1/teacher/dashboard.
type TeacherDashboardResponse struct {
	ClassCount         int64                 `json:"class_count"`
	AssignmentCount    int64                 `json:"assignment_count"`
	SubmittedCount     int64                 `json:"submitted_count"`
	GradedCount        int64                 `json:"graded_count"`
	PendingReviewCount int64                 `json:"pending_review_count"`
	NearestDeadlines   []TeacherDeadlineItem `json:"nearest_deadlines"`
}

// TeacherClassListItem adalah satu baris daftar kelas guru. Mapel ikut
// ditampilkan karena mapel yang sama bisa diajar guru berbeda di kelas lain.
type TeacherClassListItem struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	SubjectID       int64  `json:"subject_id"`
	SubjectName     string `json:"subject_name"`
	StudentCount    int64  `json:"student_count"`
	AssignmentCount int64  `json:"assignment_count"`
}

// TeacherClassListResponse adalah isi data GET /api/v1/teacher/classes.
type TeacherClassListResponse struct {
	Items []TeacherClassListItem `json:"items"`
}

// TeacherClassStudentItem hanya memuat identitas siswa, tanpa nilai.
type TeacherClassStudentItem struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	IsActive bool   `json:"is_active"`
}

// TeacherClassAssignmentItem adalah tugas milik guru pada satu kelas.
type TeacherClassAssignmentItem struct {
	ID     int64     `json:"id"`
	Title  string    `json:"title"`
	Status string    `json:"status"`
	DueAt  time.Time `json:"due_at"`
}

// TeacherClassSubjectItem adalah mapel yang diajar guru di kelas tersebut.
type TeacherClassSubjectItem struct {
	ClassSubjectID int64  `json:"class_subject_id"`
	SubjectID      int64  `json:"subject_id"`
	SubjectName    string `json:"subject_name"`
}

// TeacherClassDetailResponse adalah isi data GET /api/v1/teacher/classes/:id.
type TeacherClassDetailResponse struct {
	ID          int64                        `json:"id"`
	Name        string                       `json:"name"`
	Subjects    []TeacherClassSubjectItem    `json:"subjects"`
	Students    []TeacherClassStudentItem    `json:"students"`
	Assignments []TeacherClassAssignmentItem `json:"assignments"`
}

// TeacherService melayani kebutuhan BE-07 dan BE-08. Semua metode menerima ID akun User
// dari token, lalu memetakannya ke profil Teacher.
type TeacherService interface {
	GetDashboard(userID int64) (*TeacherDashboardResponse, error)
	ListClasses(userID int64) (*TeacherClassListResponse, error)
	GetClassDetail(userID, classID int64) (*TeacherClassDetailResponse, error)

	// BE-08: Assignment CRUD
	ListAssignments(userID int64, statusFilter *string, classIDFilter *int64, page, limit int) (*AssignmentListResponse, error)
	GetAssignmentDetail(userID, assignmentID int64) (*dto.AssignmentDetailResponse, error)
	GetAssignmentDefaults() *dto.AssignmentDefaultsResponse
	CreateAssignment(userID int64, req *dto.CreateAssignmentRequest) (*dto.AssignmentDetailResponse, error)
	UpdateAssignment(userID, assignmentID int64, req *dto.UpdateAssignmentRequest) (*dto.AssignmentDetailResponse, error)

	// BE-09: Publish and Close
	PublishAssignment(userID, assignmentID int64) (*dto.AssignmentDetailResponse, error)
	CloseAssignment(userID, assignmentID int64) (*dto.AssignmentDetailResponse, error)
	DeleteAssignment(userID, assignmentID int64) error

	// BE-15: monitoring pengerjaan dan metrik indikator.
	ListAssignmentSubmissions(userID, assignmentID int64, statusFilter *string, search string, page, limit int) (*dto.TeacherSubmissionListResponse, error)
	GetSubmissionDetail(userID, submissionID int64) (*dto.TeacherSubmissionDetailResponse, error)

	// BE-16: replay pengerjaan dan linimasa aktivitas. Replay dibatasi per
	// halaman lewat afterSeq (seq terakhir yang sudah diterima) dan limit.
	GetSubmissionReplay(userID, submissionID int64, answerID *int64, afterSeq, limit int) (*dto.TeacherSubmissionReplayResponse, error)
	GetSubmissionTimeline(userID, submissionID int64) (*dto.TeacherSubmissionTimelineResponse, error)

	// BE-17: penilaian manual dan otomatis.
	GradeSubmission(userID, submissionID int64, request dto.GradeSubmissionRequest) (*dto.GradeSubmissionResponse, error)
	AutoGradeSubmission(userID, submissionID int64) (*dto.AutoGradeSubmissionResponse, error)

	// BE-18: ekspor nilai CSV.
	ExportAssignmentGrades(userID, assignmentID int64) ([]byte, error)

	// BE-24: pasang hook pembuatan referensi AI yang dijalankan setelah tugas
	// berhasil terbit. Implementasi uji boleh membiarkan hook nil.
	SetAIReferenceGenerator(generator AIReferenceGenerator)
}

type teacherService struct {
	repo repository.TeacherRepository
	now  func() time.Time

	// referenceGenerator adalah hook BE-24 yang dijalankan setelah tugas
	// berhasil terbit; nil berarti fitur referensi AI tidak aktif.
	referenceGenerator AIReferenceGenerator
}

// AIReferenceGenerator adalah kontrak pembuatan referensi jawaban AI yang
// dipanggil alur terbit (BE-09) setelah PublishAssignment sukses (BE-24).
// Terbit tidak boleh gagal gara-gara AI, sehingga pemanggil mengabaikan
// kesalahan dari generator ini.
type AIReferenceGenerator interface {
	GenerateForAssignment(assignmentID int64) error
}

// SetAIReferenceGenerator memasang hook referensi AI tanpa mengubah tanda
// tangan NewTeacherService.
func (s *teacherService) SetAIReferenceGenerator(generator AIReferenceGenerator) {
	s.referenceGenerator = generator
}

func NewTeacherService(repo repository.TeacherRepository) TeacherService {
	return &teacherService{repo: repo, now: time.Now}
}

func (s *teacherService) GetDashboard(userID int64) (*TeacherDashboardResponse, error) {
	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	snapshot, err := s.repo.GetDashboard(teacher.ID, s.now())
	if err != nil {
		return nil, err
	}

	result := &TeacherDashboardResponse{
		ClassCount:         snapshot.ClassCount,
		AssignmentCount:    snapshot.AssignmentCount,
		SubmittedCount:     snapshot.SubmittedCount,
		GradedCount:        snapshot.GradedCount,
		PendingReviewCount: snapshot.PendingReviewCount,
		NearestDeadlines:   make([]TeacherDeadlineItem, 0, len(snapshot.NearestDeadlines)),
	}
	for _, deadline := range snapshot.NearestDeadlines {
		result.NearestDeadlines = append(result.NearestDeadlines, TeacherDeadlineItem{
			AssignmentID: deadline.AssignmentID,
			Title:        deadline.Title,
			ClassName:    deadline.ClassName,
			DueAt:        deadline.DueAt,
		})
	}
	return result, nil
}

func (s *teacherService) ListClasses(userID int64) (*TeacherClassListResponse, error) {
	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	classes, err := s.repo.ListClasses(teacher.ID)
	if err != nil {
		return nil, err
	}

	result := &TeacherClassListResponse{
		Items: make([]TeacherClassListItem, 0, len(classes)),
	}
	for _, class := range classes {
		result.Items = append(result.Items, TeacherClassListItem{
			ID:              class.ClassID,
			Name:            class.ClassName,
			SubjectID:       class.SubjectID,
			SubjectName:     class.SubjectName,
			StudentCount:    class.StudentCount,
			AssignmentCount: class.AssignmentCount,
		})
	}
	return result, nil
}

func (s *teacherService) GetClassDetail(userID, classID int64) (*TeacherClassDetailResponse, error) {
	if classID < 1 {
		return nil, ErrClassNotFound
	}

	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	detail, err := s.repo.FindClassDetail(teacher.ID, classID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrClassNotFound):
			return nil, ErrClassNotFound
		case errors.Is(err, repository.ErrTeacherNotInClass):
			return nil, ErrTeacherNotInClass
		default:
			return nil, err
		}
	}

	result := &TeacherClassDetailResponse{
		ID:          detail.ID,
		Name:        detail.Name,
		Subjects:    make([]TeacherClassSubjectItem, 0, len(detail.Subjects)),
		Students:    make([]TeacherClassStudentItem, 0, len(detail.Students)),
		Assignments: make([]TeacherClassAssignmentItem, 0, len(detail.Assignments)),
	}
	for _, subject := range detail.Subjects {
		result.Subjects = append(result.Subjects, TeacherClassSubjectItem{
			ClassSubjectID: subject.ClassSubjectID,
			SubjectID:      subject.SubjectID,
			SubjectName:    subject.SubjectName,
		})
	}
	for _, student := range detail.Students {
		result.Students = append(result.Students, TeacherClassStudentItem{
			ID:       student.ID,
			Name:     student.Name,
			Email:    student.Email,
			IsActive: student.IsActive,
		})
	}
	for _, assignment := range detail.Assignments {
		result.Assignments = append(result.Assignments, TeacherClassAssignmentItem{
			ID:     assignment.ID,
			Title:  assignment.Title,
			Status: assignment.Status,
			DueAt:  assignment.DueAt,
		})
	}
	return result, nil
}

// AssignmentListResponse adalah respons daftar tugas dengan pagination.
type AssignmentListResponse struct {
	Items []dto.AssignmentListItem `json:"items"`
	Total int64                    `json:"total"`
	Page  int                      `json:"page"`
	Limit int                      `json:"limit"`
}

// ListAssignments mengembalikan daftar tugas guru dengan filter dan pagination.
func (s *teacherService) ListAssignments(userID int64, statusFilter *string, classIDFilter *int64, page, limit int) (*AssignmentListResponse, error) {
	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	items, total, err := s.repo.ListAssignments(teacher.ID, statusFilter, classIDFilter, page, limit)
	if err != nil {
		return nil, err
	}

	dtoItems := make([]dto.AssignmentListItem, len(items))
	for i, item := range items {
		dtoItems[i] = dto.AssignmentListItem{
			ID:              item.ID,
			Title:           item.Title,
			ClassID:         item.ClassID,
			ClassName:       item.ClassName,
			SubjectName:     item.SubjectName,
			Status:          item.Status,
			DueAt:           item.DueAt,
			QuestionCount:   item.QuestionCount,
			SubmissionCount: item.SubmissionCount,
			GradedCount:     item.GradedCount,
		}
	}

	return &AssignmentListResponse{
		Items: dtoItems,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

// GetAssignmentDetail mengembalikan detail tugas lengkap.
func (s *teacherService) GetAssignmentDetail(userID, assignmentID int64) (*dto.AssignmentDetailResponse, error) {
	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	detail, err := s.repo.FindAssignmentByID(assignmentID)
	if err != nil {
		if errors.Is(err, repository.ErrAssignmentNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}

	isOwner, err := s.repo.CheckAssignmentOwnership(assignmentID, teacher.ID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrAssignmentForbidden
	}

	questions := make([]dto.QuestionResponse, len(detail.Questions))
	for i, q := range detail.Questions {
		var altKeywords []string
		if q.AltKeywords != nil {
			if err := json.Unmarshal(q.AltKeywords, &altKeywords); err != nil {
				return nil, err
			}
		}

		questions[i] = dto.QuestionResponse{
			ID:          q.ID,
			OrderNo:     q.OrderNo,
			Type:        q.Type,
			Prompt:      q.Prompt,
			Language:    q.Language,
			Weight:      q.Weight,
			AnswerKey:   q.AnswerKey,
			AltKeywords: altKeywords,
		}
	}

	submissions := make([]dto.SubmissionSummary, len(detail.Submissions))
	for i, sub := range detail.Submissions {
		submissions[i] = dto.SubmissionSummary{
			StudentID:   sub.StudentID,
			StudentName: sub.StudentName,
			Status:      sub.Status,
			SubmittedAt: sub.SubmittedAt,
			TotalScore:  sub.TotalScore,
		}
	}

	return &dto.AssignmentDetailResponse{
		ID:                 detail.Assignment.ID,
		ClassID:            detail.ClassID,
		ClassName:          detail.ClassName,
		SubjectName:        detail.SubjectName,
		Title:              detail.Assignment.Title,
		Instructions:       detail.Assignment.Instructions,
		DueAt:              detail.Assignment.DueAt,
		TimeLimitMinutes:   detail.Assignment.TimeLimitMinutes,
		Status:             detail.Assignment.Status,
		PasteHigh:          detail.Assignment.PasteHigh,
		PasteMedium:        detail.Assignment.PasteMedium,
		Questions:          questions,
		Submissions:        submissions,
		AIReferenceEnabled: detail.Assignment.AIReferenceEnabled,
		PublishedAt:        detail.Assignment.PublishedAt,
		CreatedAt:          detail.Assignment.CreatedAt,
		UpdatedAt:          detail.Assignment.UpdatedAt,
	}, nil
}

// GetAssignmentDefaults mengembalikan nilai default untuk tugas baru.
func (s *teacherService) GetAssignmentDefaults() *dto.AssignmentDefaultsResponse {
	pasteHigh, pasteMedium, timeLimitMinutes := s.repo.GetAssignmentDefaults()
	return &dto.AssignmentDefaultsResponse{
		PasteHigh:        pasteHigh,
		PasteMedium:      pasteMedium,
		TimeLimitMinutes: timeLimitMinutes,
	}
}

// CreateAssignment membuat tugas baru dengan validasi lengkap.
// Ambang tempel bersifat opsional: bila guru tidak mengisinya (keduanya 0),
// server memakai ambang default dari Pengaturan Sistem (BE-19).
func (s *teacherService) CreateAssignment(userID int64, req *dto.CreateAssignmentRequest) (*dto.AssignmentDetailResponse, error) {
	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	// Ambang tidak diisi → pakai default Pengaturan Sistem.
	pasteHigh, pasteMedium := req.PasteHigh, req.PasteMedium
	if pasteHigh == 0 && pasteMedium == 0 {
		pasteHigh, pasteMedium, _ = s.repo.GetAssignmentDefaults()
	}

	// Validasi paste thresholds
	if pasteHigh <= pasteMedium {
		return nil, ErrPasteThresholdInvalid
	}

	// Validasi questions
	if err := validateQuestions(req.Questions); err != nil {
		return nil, err
	}

	// Petakan ID kelas ke ClassSubject yang diajar guru ini.
	classSubjectID, err := s.repo.FindClassSubjectIDForTeacher(req.ClassID, teacher.ID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherNotInClass) {
			return nil, ErrClassNotTaughtByYou
		}
		return nil, err
	}

	// Buat assignment model
	assignment := &model.Assignment{
		ClassSubjectID:   classSubjectID,
		CreatedBy:        teacher.ID,
		Title:            req.Title,
		Instructions:     req.Instructions,
		DueAt:            req.DueAt,
		TimeLimitMinutes: req.TimeLimitMinutes,
		Status:           "draft",
		PasteHigh:        pasteHigh,
		PasteMedium:      pasteMedium,
	}

	// Buat questions
	questions := make([]model.Question, len(req.Questions))
	for i, q := range req.Questions {
		var altKeywords []byte
		if len(q.AltKeywords) > 0 {
			altKeywords, err = json.Marshal(q.AltKeywords)
			if err != nil {
				return nil, err
			}
		}

		questions[i] = model.Question{
			OrderNo:     q.OrderNo,
			Type:        q.Type,
			Prompt:      q.Prompt,
			Language:    q.Language,
			Weight:      q.Weight,
			AnswerKey:   q.AnswerKey,
			AltKeywords: altKeywords,
		}
	}

	// Simpan ke database
	if err := s.repo.CreateAssignment(assignment, questions); err != nil {
		return nil, err
	}

	// Return detail
	return s.GetAssignmentDetail(userID, assignment.ID)
}

// UpdateAssignment mengubah tugas dengan validasi lengkap.
func (s *teacherService) UpdateAssignment(userID, assignmentID int64, req *dto.UpdateAssignmentRequest) (*dto.AssignmentDetailResponse, error) {
	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	// Ambil assignment yang ada lebih dulu agar not-found bisa dibedakan
	// dari tugas yang bukan milik guru ini.
	detail, err := s.repo.FindAssignmentByID(assignmentID)
	if err != nil {
		if errors.Is(err, repository.ErrAssignmentNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}

	isOwner, err := s.repo.CheckAssignmentOwnership(assignmentID, teacher.ID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrAssignmentForbidden
	}

	// Isi tugas terkunci sejak diterbitkan. Draf tetap bisa diubah.
	if detail.Assignment.Status != "draft" {
		return nil, ErrAssignmentNotEditable
	}

	// Validasi paste thresholds
	if req.PasteHigh <= req.PasteMedium {
		return nil, ErrPasteThresholdInvalid
	}

	// Validasi questions
	if err := validateQuestions(req.Questions); err != nil {
		return nil, err
	}

	// Petakan kelas baru ke ClassSubject yang diajar guru ini.
	classSubjectID, err := s.repo.FindClassSubjectIDForTeacher(req.ClassID, teacher.ID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherNotInClass) {
			return nil, ErrClassNotTaughtByYou
		}
		return nil, err
	}

	// Update assignment
	assignment := &detail.Assignment
	assignment.ClassSubjectID = classSubjectID
	assignment.Title = req.Title
	assignment.Instructions = req.Instructions
	assignment.DueAt = req.DueAt
	assignment.TimeLimitMinutes = req.TimeLimitMinutes
	assignment.PasteHigh = req.PasteHigh
	assignment.PasteMedium = req.PasteMedium

	// Buat questions baru
	questions := make([]model.Question, len(req.Questions))
	for i, q := range req.Questions {
		var altKeywords []byte
		if len(q.AltKeywords) > 0 {
			altKeywords, err = json.Marshal(q.AltKeywords)
			if err != nil {
				return nil, err
			}
		}

		questions[i] = model.Question{
			OrderNo:     q.OrderNo,
			Type:        q.Type,
			Prompt:      q.Prompt,
			Language:    q.Language,
			Weight:      q.Weight,
			AnswerKey:   q.AnswerKey,
			AltKeywords: altKeywords,
		}
	}

	// Update di database
	if err := s.repo.UpdateAssignment(assignment, questions); err != nil {
		return nil, err
	}

	// Return detail
	return s.GetAssignmentDetail(userID, assignmentID)
}

// DeleteAssignment menghapus tugas.
func (s *teacherService) DeleteAssignment(userID, assignmentID int64) error {
	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return ErrTeacherProfileNotFound
		}
		return err
	}

	detail, err := s.repo.FindAssignmentByID(assignmentID)
	if err != nil {
		if errors.Is(err, repository.ErrAssignmentNotFound) {
			return ErrAssignmentNotFound
		}
		return err
	}

	isOwner, err := s.repo.CheckAssignmentOwnership(assignmentID, teacher.ID)
	if err != nil {
		return err
	}
	if !isOwner {
		return ErrAssignmentForbidden
	}

	// Hanya draf yang boleh dihapus.
	if detail.Assignment.Status != "draft" {
		return ErrAssignmentNotEditable
	}

	hasSubmissions, err := s.repo.HasSubmissions(assignmentID)
	if err != nil {
		return err
	}
	if hasSubmissions {
		return ErrAssignmentNotEditable
	}

	return s.repo.DeleteAssignment(assignmentID)
}

// questionRequestFromModels mengubah soal tersimpan menjadi bentuk validasi
// yang sama dengan input create/update.
func questionRequestFromModels(questions []model.Question) []dto.QuestionRequest {
	result := make([]dto.QuestionRequest, len(questions))
	for i, q := range questions {
		result[i] = dto.QuestionRequest{
			OrderNo:   q.OrderNo,
			Type:      q.Type,
			Prompt:    q.Prompt,
			Language:  q.Language,
			Weight:    q.Weight,
			AnswerKey: q.AnswerKey,
		}
	}
	return result
}

// validateQuestions memvalidasi semua soal sesuai requirement BE-08.
func validateQuestions(questions []dto.QuestionRequest) error {
	if len(questions) == 0 {
		return ErrNoQuestions
	}

	orderMap := make(map[int]bool)
	previousOrder := 0
	for _, q := range questions {
		// Cek tipe valid
		if q.Type != "essay" && q.Type != "code" && q.Type != "query" && q.Type != "short" {
			return ErrInvalidQuestionType
		}

		// Cek weight
		if q.Weight <= 0 {
			return ErrInvalidWeight
		}

		// Cek language untuk code/query
		if (q.Type == "code" || q.Type == "query") && (q.Language == nil || *q.Language == "") {
			return ErrLanguageRequired
		}

		// Cek answer_key untuk short
		if q.Type == "short" && (q.AnswerKey == nil || *q.AnswerKey == "") {
			return ErrAnswerKeyRequired
		}

		// Cek duplicate order_no
		if orderMap[q.OrderNo] {
			return ErrDuplicateOrderNo
		}

		// Nomor urut harus naik sesuai urutan soal.
		if q.OrderNo <= previousOrder {
			return ErrOrderNoNotSequential
		}

		orderMap[q.OrderNo] = true
		previousOrder = q.OrderNo
	}

	return nil
}

// PublishAssignment menerbitkan tugas dengan validasi lengkap.
func (s *teacherService) PublishAssignment(userID, assignmentID int64) (*dto.AssignmentDetailResponse, error) {
	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	detail, err := s.repo.FindAssignmentByID(assignmentID)
	if err != nil {
		if errors.Is(err, repository.ErrAssignmentNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}

	isOwner, err := s.repo.CheckAssignmentOwnership(assignmentID, teacher.ID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrAssignmentForbidden
	}

	// Validasi: harus status draft
	if detail.Assignment.Status == "published" {
		return nil, ErrAssignmentAlreadyPublished
	}
	if detail.Assignment.Status == "closed" {
		return nil, ErrAssignmentAlreadyClosed
	}

	// Validasi: minimal 1 soal
	questionCount, err := s.repo.CountQuestions(assignmentID)
	if err != nil {
		return nil, err
	}
	if questionCount == 0 {
		return nil, ErrNoQuestions
	}

	// Validasi ulang seluruh soal sebelum terbit.
	if err := validateQuestions(questionRequestFromModels(detail.Questions)); err != nil {
		return nil, ErrAssignmentNotPublishable
	}

	// Validasi: due_at masih di masa depan
	now := s.now()
	if detail.Assignment.DueAt.Before(now) || detail.Assignment.DueAt.Equal(now) {
		return nil, ErrDeadlineInPast
	}

	// Publish assignment
	if err := s.repo.PublishAssignment(assignmentID, now); err != nil {
		return nil, err
	}

	// BE-24: buat referensi jawaban AI untuk soal essay/code/query. Kegagalan
	// apa pun dari sini (AI mati, waktu habis, simpan gagal) tidak pernah
	// menggagalkan terbit — sesuai task: "Terbit tidak boleh gagal gara-gara AI".
	if s.referenceGenerator != nil {
		_ = s.referenceGenerator.GenerateForAssignment(assignmentID)
	}

	// Return updated detail
	return s.GetAssignmentDetail(userID, assignmentID)
}

// CloseAssignment menutup tugas yang sudah published.
func (s *teacherService) CloseAssignment(userID, assignmentID int64) (*dto.AssignmentDetailResponse, error) {
	teacher, err := s.repo.FindTeacherByUserID(userID)
	if err != nil {
		if errors.Is(err, repository.ErrTeacherProfileNotFound) {
			return nil, ErrTeacherProfileNotFound
		}
		return nil, err
	}

	detail, err := s.repo.FindAssignmentByID(assignmentID)
	if err != nil {
		if errors.Is(err, repository.ErrAssignmentNotFound) {
			return nil, ErrAssignmentNotFound
		}
		return nil, err
	}

	isOwner, err := s.repo.CheckAssignmentOwnership(assignmentID, teacher.ID)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, ErrAssignmentForbidden
	}

	// Validasi: harus status published
	if detail.Assignment.Status == "draft" {
		return nil, ErrAssignmentNotPublishable
	}
	if detail.Assignment.Status == "closed" {
		return nil, ErrAssignmentAlreadyClosed
	}

	// Close assignment
	if err := s.repo.CloseAssignment(assignmentID); err != nil {
		return nil, err
	}

	// Return updated detail
	return s.GetAssignmentDetail(userID, assignmentID)
}
