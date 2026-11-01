package service

import (
	"errors"
	"time"

	"backend/internal/repository"
)

var (
	// ErrTeacherProfileNotFound dikembalikan saat akun berperan guru belum
	// punya profil Teacher, sehingga tidak ada data yang bisa ditampilkan.
	ErrTeacherProfileNotFound = errors.New("akun ini tidak memiliki profil guru")

	// ErrTeacherNotInClass dikembalikan saat guru membuka kelas yang bukan
	// diajarnya.
	ErrTeacherNotInClass = errors.New("anda tidak mengajar kelas ini")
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

// TeacherClassListItem adalah satu baris daftar kelas guru. Satu kelas bisa
// muncul beberapa kali jika guru mengajar lebih dari satu mapel di kelas itu.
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

// TeacherService melayani kebutuhan BE-07. Semua metode menerima ID akun User
// dari token, lalu memetakannya ke profil Teacher.
type TeacherService interface {
	GetDashboard(userID int64) (*TeacherDashboardResponse, error)
	ListClasses(userID int64) (*TeacherClassListResponse, error)
	GetClassDetail(userID, classID int64) (*TeacherClassDetailResponse, error)
}

type teacherService struct {
	repo repository.TeacherRepository
	now  func() time.Time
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
