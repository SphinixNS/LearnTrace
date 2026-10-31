package service

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"backend/internal/repository"
)

const (
	defaultClassPageLimit = 10
	maxClassPageLimit     = 100
	maxClassNameLength    = 120
)

var (
	ErrClassNameRequired     = errors.New("nama kelas wajib diisi")
	ErrClassNameTooLong      = errors.New("nama kelas maksimal 120 karakter")
	ErrClassNameAlreadyUsed  = errors.New("nama kelas sudah dipakai")
	ErrClassNotEmpty         = errors.New("kelas masih berisi siswa atau sudah memiliki tugas")
	ErrStudentIDRequired     = errors.New("student_id wajib berupa angka positif")
	ErrStudentNotFound       = errors.New("siswa tidak ditemukan")
	ErrStudentAlreadyInClass = errors.New("siswa sudah terdaftar di kelas ini")
	ErrStudentHasClass       = errors.New("siswa sudah memiliki kelas lain; konfirmasi pemindahan dengan move=true")
	ErrStudentNotInClass     = errors.New("siswa tidak terdaftar di kelas ini")
)

type ListClassesQuery struct {
	Search string
	Page   int
	Limit  int
}

type AdminClassListItem struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	StudentCount int64     `json:"student_count"`
	SubjectCount int64     `json:"subject_count"`
	CreatedAt    time.Time `json:"created_at"`
}

type AdminClassListResponse struct {
	Items []AdminClassListItem `json:"items"`
	Total int64                `json:"total"`
	Page  int                  `json:"page"`
	Limit int                  `json:"limit"`
}

type CreateClassRequest struct {
	Name string `json:"name"`
}

type UpdateClassRequest struct {
	Name string `json:"name"`
}

type AddClassStudentRequest struct {
	StudentID int64 `json:"student_id"`
	Move      bool  `json:"move"`
}

type AdminClassCreated struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type AdminClassStudent struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	IsActive bool   `json:"is_active"`
}

type AdminClassSubject struct {
	ClassSubjectID int64  `json:"class_subject_id"`
	SubjectID      int64  `json:"subject_id"`
	SubjectName    string `json:"subject_name"`
	TeacherID      int64  `json:"teacher_id"`
	TeacherName    string `json:"teacher_name"`
}

type AdminClassDetail struct {
	ID       int64               `json:"id"`
	Name     string              `json:"name"`
	Students []AdminClassStudent `json:"students"`
	Subjects []AdminClassSubject `json:"subjects"`
}

type AdminClassService interface {
	ListClasses(query ListClassesQuery) (*AdminClassListResponse, error)
	CreateClass(req CreateClassRequest) (*AdminClassCreated, error)
	GetClassByID(id int64) (*AdminClassDetail, error)
	UpdateClass(id int64, req UpdateClassRequest) (*AdminClassCreated, error)
	DeleteClass(id int64) error
	AddStudentToClass(classID int64, req AddClassStudentRequest) error
	RemoveStudentFromClass(classID, studentID int64) error
}

func (s *adminClassService) CreateClass(req CreateClassRequest) (*AdminClassCreated, error) {
	name, err := validateClassName(req.Name)
	if err != nil {
		return nil, err
	}

	class, err := s.repo.CreateClass(name)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateClassName) {
			return nil, ErrClassNameAlreadyUsed
		}
		return nil, err
	}
	return &AdminClassCreated{
		ID:        class.ID,
		Name:      class.Name,
		CreatedAt: class.CreatedAt,
	}, nil
}

func (s *adminClassService) UpdateClass(id int64, req UpdateClassRequest) (*AdminClassCreated, error) {
	name, err := validateClassName(req.Name)
	if err != nil {
		return nil, err
	}

	class, err := s.repo.UpdateClass(id, name)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDuplicateClassName):
			return nil, ErrClassNameAlreadyUsed
		case errors.Is(err, repository.ErrClassNotFound):
			return nil, ErrClassNotFound
		default:
			return nil, err
		}
	}
	return &AdminClassCreated{
		ID:        class.ID,
		Name:      class.Name,
		CreatedAt: class.CreatedAt,
	}, nil
}

func (s *adminClassService) DeleteClass(id int64) error {
	err := s.repo.DeleteClass(id)
	if errors.Is(err, repository.ErrClassNotFound) {
		return ErrClassNotFound
	}
	if errors.Is(err, repository.ErrClassNotEmpty) {
		return ErrClassNotEmpty
	}
	return err
}

func (s *adminClassService) AddStudentToClass(classID int64, req AddClassStudentRequest) error {
	if req.StudentID < 1 {
		return ErrStudentIDRequired
	}

	err := s.repo.AddStudentToClass(classID, req.StudentID, req.Move)
	switch {
	case errors.Is(err, repository.ErrClassNotFound):
		return ErrClassNotFound
	case errors.Is(err, repository.ErrStudentNotFound):
		return ErrStudentNotFound
	case errors.Is(err, repository.ErrStudentAlreadyInClass):
		return ErrStudentAlreadyInClass
	case errors.Is(err, repository.ErrStudentHasClass):
		return ErrStudentHasClass
	default:
		return err
	}
}

func (s *adminClassService) RemoveStudentFromClass(classID, studentID int64) error {
	if studentID < 1 {
		return ErrStudentIDRequired
	}

	err := s.repo.RemoveStudentFromClass(classID, studentID)
	switch {
	case errors.Is(err, repository.ErrClassNotFound):
		return ErrClassNotFound
	case errors.Is(err, repository.ErrStudentNotFound):
		return ErrStudentNotFound
	case errors.Is(err, repository.ErrStudentNotInClass):
		return ErrStudentNotInClass
	default:
		return err
	}
}

func validateClassName(rawName string) (string, error) {
	name := strings.TrimSpace(rawName)
	if name == "" {
		return "", ErrClassNameRequired
	}
	if utf8.RuneCountInString(name) > maxClassNameLength {
		return "", ErrClassNameTooLong
	}
	return name, nil
}

type adminClassService struct {
	repo repository.AdminClassRepository
}

func NewAdminClassService(repo repository.AdminClassRepository) AdminClassService {
	return &adminClassService{repo: repo}
}

func (s *adminClassService) GetClassByID(id int64) (*AdminClassDetail, error) {
	class, err := s.repo.FindClassByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrClassNotFound) {
			return nil, ErrClassNotFound
		}
		return nil, err
	}

	detail := &AdminClassDetail{
		ID:       class.ID,
		Name:     class.Name,
		Students: make([]AdminClassStudent, 0, len(class.ClassStudents)),
		Subjects: make([]AdminClassSubject, 0, len(class.ClassSubjects)),
	}
	for _, membership := range class.ClassStudents {
		student := membership.Student
		detail.Students = append(detail.Students, AdminClassStudent{
			ID:       student.ID,
			Name:     student.Name,
			Email:    student.User.Email,
			IsActive: student.User.IsActive,
		})
	}
	for _, classSubject := range class.ClassSubjects {
		detail.Subjects = append(detail.Subjects, AdminClassSubject{
			ClassSubjectID: classSubject.ID,
			SubjectID:      classSubject.SubjectID,
			SubjectName:    classSubject.Subject.Name,
			TeacherID:      classSubject.TeacherID,
			TeacherName:    classSubject.Teacher.Name,
		})
	}
	return detail, nil
}

func (s *adminClassService) ListClasses(query ListClassesQuery) (*AdminClassListResponse, error) {
	query.Search = strings.TrimSpace(query.Search)
	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = defaultClassPageLimit
	}
	if query.Limit > maxClassPageLimit {
		query.Limit = maxClassPageLimit
	}

	filter := repository.AdminClassFilter{
		Search: query.Search,
		Offset: (query.Page - 1) * query.Limit,
		Limit:  query.Limit,
	}
	total, err := s.repo.CountClasses(filter.Search)
	if err != nil {
		return nil, err
	}
	classes, err := s.repo.ListClassSummaries(filter)
	if err != nil {
		return nil, err
	}

	result := &AdminClassListResponse{
		Items: make([]AdminClassListItem, 0, len(classes)),
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
	}
	for _, class := range classes {
		result.Items = append(result.Items, AdminClassListItem{
			ID:           class.ID,
			Name:         class.Name,
			StudentCount: class.StudentCount,
			SubjectCount: class.SubjectCount,
			CreatedAt:    class.CreatedAt,
		})
	}
	return result, nil
}
