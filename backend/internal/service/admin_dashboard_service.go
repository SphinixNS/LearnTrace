package service

import "backend/internal/repository"

type AdminDashboardService interface {
	GetDashboard() (*repository.AdminDashboardSnapshot, error)
}

type adminDashboardService struct {
	repo repository.AdminDashboardRepository
}

func NewAdminDashboardService(repo repository.AdminDashboardRepository) AdminDashboardService {
	return &adminDashboardService{repo: repo}
}

func (s *adminDashboardService) GetDashboard() (*repository.AdminDashboardSnapshot, error) {
	return s.repo.GetAdminDashboard()
}
