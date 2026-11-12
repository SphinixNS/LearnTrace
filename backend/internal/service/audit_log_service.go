package service

import (
	"encoding/json"
	"strings"
	"time"

	"backend/internal/repository"
)

const (
	defaultAuditPageLimit = 20
	maxAuditPageLimit     = 100
)

// AuditLogQuery adalah parameter daftar log audit yang sudah diurai handler.
type AuditLogQuery struct {
	Action     string
	ActorRole  string
	ActorEmail string
	TargetType string
	DateFrom   *time.Time
	DateTo     *time.Time
	Search     string
	Page       int
	Limit      int
}

// AuditLogItem adalah satu baris log audit yang dikirim ke frontend.
type AuditLogItem struct {
	ID          int64           `json:"id"`
	At          time.Time       `json:"at"`
	ActorUserID *int64          `json:"actor_user_id"`
	ActorEmail  string          `json:"actor_email"`
	ActorRole   *string         `json:"actor_role"`
	Action      string          `json:"action"`
	TargetType  *string         `json:"target_type"`
	TargetID    *int64          `json:"target_id"`
	Detail      json.RawMessage `json:"detail"`
}

// AuditLogListResponse adalah isi data GET /api/v1/admin/audit-logs.
type AuditLogListResponse struct {
	Items []AuditLogItem `json:"items"`
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
}

// AuditLogService mendefinisikan logika bisnis pembacaan log audit.
type AuditLogService interface {
	List(query AuditLogQuery) (*AuditLogListResponse, error)
}

type auditLogService struct {
	repo repository.AuditLogRepository
}

// NewAuditLogService membuat instance baru AuditLogService.
func NewAuditLogService(repo repository.AuditLogRepository) AuditLogService {
	return &auditLogService{repo: repo}
}

func (s *auditLogService) List(query AuditLogQuery) (*AuditLogListResponse, error) {
	query.Action = strings.TrimSpace(query.Action)
	query.ActorRole = strings.ToLower(strings.TrimSpace(query.ActorRole))
	query.ActorEmail = strings.TrimSpace(query.ActorEmail)
	query.TargetType = strings.TrimSpace(query.TargetType)
	query.Search = strings.TrimSpace(query.Search)

	if query.Page < 1 {
		query.Page = 1
	}
	if query.Limit < 1 {
		query.Limit = defaultAuditPageLimit
	}
	if query.Limit > maxAuditPageLimit {
		query.Limit = maxAuditPageLimit
	}

	filter := repository.AuditLogFilter{
		Action:     query.Action,
		ActorRole:  query.ActorRole,
		ActorEmail: query.ActorEmail,
		TargetType: query.TargetType,
		DateFrom:   query.DateFrom,
		DateTo:     query.DateTo,
		Search:     query.Search,
		Offset:     (query.Page - 1) * query.Limit,
		Limit:      query.Limit,
	}

	total, err := s.repo.Count(filter)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.List(filter)
	if err != nil {
		return nil, err
	}

	result := &AuditLogListResponse{
		Items: make([]AuditLogItem, 0, len(rows)),
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
	}
	for _, row := range rows {
		item := AuditLogItem{
			ID:          row.ID,
			At:          row.CreatedAt,
			ActorUserID: row.ActorUserID,
			ActorEmail:  row.ActorEmail,
			ActorRole:   row.ActorRole,
			Action:      row.Action,
			TargetType:  row.TargetType,
			TargetID:    row.TargetID,
			Detail:      row.Detail,
		}
		// Pengaman tambahan kalau database tidak mendukung ekspresi JSON:
		// email pelaku login gagal tetap terbaca dari detail.
		if item.ActorEmail == "" && len(row.Detail) > 0 {
			var detail struct {
				Email string `json:"email"`
			}
			if json.Unmarshal(row.Detail, &detail) == nil {
				item.ActorEmail = detail.Email
			}
		}
		result.Items = append(result.Items, item)
	}

	return result, nil
}
