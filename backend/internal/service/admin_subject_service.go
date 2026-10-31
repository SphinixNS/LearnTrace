package service

import (
	"errors"
	"strings"
	"unicode/utf8"

	"backend/internal/repository"
)

const (
	defaultSubjectPageLimit = 20
	maxSubjectPageLimit     = 100
	maxSubjectNameLength    = 120
)

// Kesalahan domain bisnis untuk fitur mapel dan penautan guru (BE-04).
var (
	ErrSubjectNameRequired       = errors.New("nama mata pelajaran wajib diisi")
	ErrSubjectNameTooLong        = errors.New("nama mata pelajaran maksimal 120 karakter")
	ErrSubjectNameAlreadyUsed    = errors.New("nama mata pelajaran sudah digunakan")
	ErrSubjectInUse              = errors.New("mata pelajaran masih digunakan oleh guru atau kelas")
	ErrTeacherSubjectMismatch    = errors.New("guru yang dipilih bukan pemegang mata pelajaran tersebut")
	ErrClassSubjectAlreadyExists = errors.New("mata pelajaran sudah ditautkan ke kelas ini")
	ErrClassIDRequired           = errors.New("kelas wajib dipilih")
	ErrSubjectIDRequired         = errors.New("mata pelajaran wajib dipilih")
	ErrTeacherIDRequired         = errors.New("guru wajib dipilih")
	ErrInvalidPage               = errors.New("page minimal 1")
	ErrInvalidLimit              = errors.New("limit harus antara 1 dan 100")
	ErrInvalidID                 = errors.New("id tidak valid")
)

// ListSubjectsQuery menyimpan parameter query untuk GET /api/v1/admin/subjects.
type ListSubjectsQuery struct {
	Search string
	Page   int
	Limit  int
}

// ListSubjectsResponse adalah data respons GET /api/v1/admin/subjects.
type ListSubjectsResponse struct {
	Items []repository.SubjectItem `json:"items"`
	Total int64                    `json:"total"`
	Page  int                      `json:"page"`
	Limit int                      `json:"limit"`
}

// CreateSubjectRequest adalah body request POST /api/v1/admin/subjects.
type CreateSubjectRequest struct {
	Name string `json:"name"`
}

// UpdateSubjectRequest adalah body request PUT /api/v1/admin/subjects/:id.
type UpdateSubjectRequest struct {
	Name string `json:"name"`
}

// TeacherOptionsResponse adalah data respons GET /api/v1/admin/teachers/options.
type TeacherOptionsResponse struct {
	Teachers []repository.TeacherOptionItem `json:"teachers"`
}

// ListClassSubjectsQuery menyimpan parameter query untuk GET /api/v1/admin/class-subjects.
type ListClassSubjectsQuery struct {
	ClassID int64
	Page    int
	Limit   int
}

// ListClassSubjectsResponse adalah data respons GET /api/v1/admin/class-subjects.
type ListClassSubjectsResponse struct {
	Items []repository.ClassSubjectItem `json:"items"`
	Total int64                         `json:"total"`
	Page  int                           `json:"page"`
	Limit int                           `json:"limit"`
}

// CreateClassSubjectRequest adalah body request POST /api/v1/admin/class-subjects.
type CreateClassSubjectRequest struct {
	ClassID   int64 `json:"class_id"`
	SubjectID int64 `json:"subject_id"`
	TeacherID int64 `json:"teacher_id"`
}

// AdminSubjectService mendefinisikan logika bisnis untuk BE-04.
type AdminSubjectService interface {
	ListSubjects(query ListSubjectsQuery) (*ListSubjectsResponse, error)
	GetSubjectByID(id int64) (*repository.SubjectDetail, error)
	CreateSubject(req CreateSubjectRequest) (*repository.SubjectItem, error)
	UpdateSubject(id int64, req UpdateSubjectRequest) (*repository.SubjectItem, error)
	DeleteSubject(id int64) error

	GetTeacherOptions() (*TeacherOptionsResponse, error)

	ListClassSubjects(query ListClassSubjectsQuery) (*ListClassSubjectsResponse, error)
	CreateClassSubject(req CreateClassSubjectRequest) (*repository.ClassSubjectItem, error)
	DeleteClassSubject(id int64) error
}

type adminSubjectService struct {
	repo repository.AdminSubjectRepository
}

// NewAdminSubjectService membuat instance baru AdminSubjectService.
func NewAdminSubjectService(repo repository.AdminSubjectRepository) AdminSubjectService {
	return &adminSubjectService{repo: repo}
}

func (s *adminSubjectService) ListSubjects(query ListSubjectsQuery) (*ListSubjectsResponse, error) {
	page := query.Page
	if page < 1 {
		page = 1
	}

	limit := query.Limit
	if limit < 1 {
		limit = defaultSubjectPageLimit
	} else if limit > maxSubjectPageLimit {
		limit = maxSubjectPageLimit
	}

	offset := (page - 1) * limit
	filter := repository.SubjectFilter{
		Search: strings.TrimSpace(query.Search),
		Limit:  limit,
		Offset: offset,
	}

	items, total, err := s.repo.ListSubjects(filter)
	if err != nil {
		return nil, err
	}

	return &ListSubjectsResponse{
		Items: items,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func (s *adminSubjectService) GetSubjectByID(id int64) (*repository.SubjectDetail, error) {
	if id <= 0 {
		return nil, ErrInvalidID
	}

	detail, err := s.repo.GetSubjectByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrSubjectNotFound) {
			return nil, ErrSubjectNotFound
		}
		return nil, err
	}
	return detail, nil
}

func (s *adminSubjectService) CreateSubject(req CreateSubjectRequest) (*repository.SubjectItem, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrSubjectNameRequired
	}
	if utf8.RuneCountInString(name) > maxSubjectNameLength {
		return nil, ErrSubjectNameTooLong
	}

	item, err := s.repo.CreateSubject(name)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateSubjectName) {
			return nil, ErrSubjectNameAlreadyUsed
		}
		return nil, err
	}
	return item, nil
}

func (s *adminSubjectService) UpdateSubject(id int64, req UpdateSubjectRequest) (*repository.SubjectItem, error) {
	if id <= 0 {
		return nil, ErrInvalidID
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrSubjectNameRequired
	}
	if utf8.RuneCountInString(name) > maxSubjectNameLength {
		return nil, ErrSubjectNameTooLong
	}

	item, err := s.repo.UpdateSubject(id, name)
	if err != nil {
		if errors.Is(err, repository.ErrSubjectNotFound) {
			return nil, ErrSubjectNotFound
		}
		if errors.Is(err, repository.ErrDuplicateSubjectName) {
			return nil, ErrSubjectNameAlreadyUsed
		}
		return nil, err
	}
	return item, nil
}

func (s *adminSubjectService) DeleteSubject(id int64) error {
	if id <= 0 {
		return ErrInvalidID
	}

	err := s.repo.DeleteSubject(id)
	if err != nil {
		if errors.Is(err, repository.ErrSubjectNotFound) {
			return ErrSubjectNotFound
		}
		if errors.Is(err, repository.ErrSubjectInUse) {
			return ErrSubjectInUse
		}
		return err
	}
	return nil
}

func (s *adminSubjectService) GetTeacherOptions() (*TeacherOptionsResponse, error) {
	teachers, err := s.repo.ListTeacherOptions()
	if err != nil {
		return nil, err
	}
	if teachers == nil {
		teachers = []repository.TeacherOptionItem{}
	}
	return &TeacherOptionsResponse{
		Teachers: teachers,
	}, nil
}

func (s *adminSubjectService) ListClassSubjects(query ListClassSubjectsQuery) (*ListClassSubjectsResponse, error) {
	page := query.Page
	if page < 1 {
		page = 1
	}

	limit := query.Limit
	if limit < 1 {
		limit = defaultSubjectPageLimit
	} else if limit > maxSubjectPageLimit {
		limit = maxSubjectPageLimit
	}

	offset := (page - 1) * limit
	filter := repository.ClassSubjectFilter{
		ClassID: query.ClassID,
		Limit:   limit,
		Offset:  offset,
	}

	items, total, err := s.repo.ListClassSubjects(filter)
	if err != nil {
		return nil, err
	}

	return &ListClassSubjectsResponse{
		Items: items,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func (s *adminSubjectService) CreateClassSubject(req CreateClassSubjectRequest) (*repository.ClassSubjectItem, error) {
	if req.ClassID <= 0 {
		return nil, ErrClassIDRequired
	}
	if req.SubjectID <= 0 {
		return nil, ErrSubjectIDRequired
	}
	if req.TeacherID <= 0 {
		return nil, ErrTeacherIDRequired
	}

	item, err := s.repo.CreateClassSubject(req.ClassID, req.SubjectID, req.TeacherID)
	if err != nil {
		if errors.Is(err, repository.ErrClassNotFound) {
			return nil, ErrClassNotFound
		}
		if errors.Is(err, repository.ErrSubjectNotFound) {
			return nil, ErrSubjectNotFound
		}
		if errors.Is(err, repository.ErrTeacherNotFound) {
			return nil, ErrTeacherNotFound
		}
		if errors.Is(err, repository.ErrTeacherSubjectMismatch) {
			return nil, ErrTeacherSubjectMismatch
		}
		if errors.Is(err, repository.ErrClassSubjectAlreadyExists) {
			return nil, ErrClassSubjectAlreadyExists
		}
		return nil, err
	}
	return item, nil
}

func (s *adminSubjectService) DeleteClassSubject(id int64) error {
	if id <= 0 {
		return ErrInvalidID
	}

	err := s.repo.DeleteClassSubject(id)
	if err != nil {
		if errors.Is(err, repository.ErrClassSubjectNotFound) {
			return ErrClassSubjectNotFound
		}
		if errors.Is(err, repository.ErrClassSubjectInUse) {
			return ErrClassSubjectInUse
		}
		return err
	}
	return nil
}
