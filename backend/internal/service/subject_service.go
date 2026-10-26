package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"errors"
)

type SubjectDTO struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	TeacherCount int64  `json:"teacher_count"`
	ClassCount   int64  `json:"class_count"`
	TeacherName  string `json:"teacher_name"`
	CanDelete    bool   `json:"can_delete"`
}

type SubjectService interface {
	GetAllSubjects() ([]SubjectDTO, error)
	CreateSubject(name string) (*model.Subject, error)
	UpdateSubject(id int64, name string) (*model.Subject, error)
	DeleteSubject(id int64) error
}

type subjectService struct {
	subjectRepo repository.SubjectRepository
}

func NewSubjectService(subjectRepo repository.SubjectRepository) SubjectService {
	return &subjectService{subjectRepo: subjectRepo}
}

func (s *subjectService) GetAllSubjects() ([]SubjectDTO, error) {
	subjects, err := s.subjectRepo.FindAll()
	if err != nil {
		return nil, err
	}

	dtos := make([]SubjectDTO, len(subjects))
	for i, sub := range subjects {
		isUsed, _ := s.subjectRepo.IsUsedByClass(sub.ID)
		
		teacherDisplay := sub.MainTeacher
		if sub.TeacherCount > 1 {
			teacherDisplay = "Beberapa guru"
		} else if sub.TeacherCount == 0 {
			teacherDisplay = "-"
		}

		dtos[i] = SubjectDTO{
			ID:           sub.ID,
			Name:         sub.Name,
			TeacherCount: sub.TeacherCount,
			ClassCount:   sub.ClassCount,
			TeacherName:  teacherDisplay,
			CanDelete:    !isUsed,
		}
	}

	return dtos, nil
}

func (s *subjectService) CreateSubject(name string) (*model.Subject, error) {
	subject := &model.Subject{
		Name: name,
	}
	err := s.subjectRepo.Create(subject)
	return subject, err
}

func (s *subjectService) UpdateSubject(id int64, name string) (*model.Subject, error) {
	subject, err := s.subjectRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	subject.Name = name
	err = s.subjectRepo.Update(subject)
	return subject, err
}

func (s *subjectService) DeleteSubject(id int64) error {
	isUsed, err := s.subjectRepo.IsUsedByClass(id)
	if err != nil {
		return err
	}
	if isUsed {
		return errors.New("mapel yang masih digunakan kelas tidak dapat dihapus")
	}

	return s.subjectRepo.Delete(id)
}
