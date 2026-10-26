package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"fmt"
)

type DashboardStats struct {
	TotalStudents          int64 `json:"total_students"`
	TotalTeachers          int64 `json:"total_teachers"`
	TotalClasses           int64 `json:"total_classes"`
	TotalSubjects          int64 `json:"total_subjects"`
	TotalActiveAssignments int64 `json:"total_active_assignments"`
	AIServiceConnected     bool  `json:"ai_service_connected"`
}

type AttentionItem struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ActionLabel string `json:"action_label,omitempty"`
}

type AdminDashboardResponse struct {
	Stats          DashboardStats    `json:"stats"`
	AttentionItems []AttentionItem   `json:"attention_items"`
	RecentLogs     []model.AuditLog `json:"recent_logs"`
}

type AdminService interface {
	GetDashboardData() (*AdminDashboardResponse, error)
}

type adminService struct {
	adminRepo repository.AdminRepository
}

func NewAdminService(adminRepo repository.AdminRepository) AdminService {
	return &adminService{adminRepo: adminRepo}
}

func (s *adminService) GetDashboardData() (*AdminDashboardResponse, error) {
	stats := DashboardStats{}

	totalStudents, _ := s.adminRepo.CountStudents()
	totalTeachers, _ := s.adminRepo.CountTeachers()
	totalClasses, _ := s.adminRepo.CountClasses()
	totalSubjects, _ := s.adminRepo.CountSubjects()
	totalActiveAssignments, _ := s.adminRepo.CountActiveAssignments()

	stats.TotalStudents = totalStudents
	stats.TotalTeachers = totalTeachers
	stats.TotalClasses = totalClasses
	stats.TotalSubjects = totalSubjects
	stats.TotalActiveAssignments = totalActiveAssignments
	stats.AIServiceConnected = true // Mocked for now

	attentionItems := []AttentionItem{}

	// 1. Students without classes
	studentsNoClass, _ := s.adminRepo.GetStudentsWithoutClassCount()
	if studentsNoClass > 0 {
		attentionItems = append(attentionItems, AttentionItem{
			Type:        "student_no_class",
			Title:       "Struktur data",
			Description: fmt.Sprintf("%d siswa belum punya kelas", studentsNoClass),
		})
	}

	// 2. Classes without subjects
	classesNoSubject, _ := s.adminRepo.GetClassesWithoutSubjects()
	for _, c := range classesNoSubject {
		attentionItems = append(attentionItems, AttentionItem{
			Type:        "class_no_subject",
			Title:       "Struktur data",
			Description: fmt.Sprintf("Kelas %s belum memiliki mapel", c.Name),
			ActionLabel: "Tautkan mapel",
		})
	}

	// 3. Inactive teachers with classes
	inactiveTeachers, _ := s.adminRepo.GetInactiveTeachersWithClasses()
	for _, t := range inactiveTeachers {
		attentionItems = append(attentionItems, AttentionItem{
			Type:        "inactive_teacher",
			Title:       "Struktur data",
			Description: fmt.Sprintf("Guru %s nonaktif tetapi masih menjadi pengampu", t.Name),
		})
	}

	logs, _ := s.adminRepo.GetLatestAuditLogs(5)

	return &AdminDashboardResponse{
		Stats:          stats,
		AttentionItems: attentionItems,
		RecentLogs:     logs,
	}, nil
}
