package repository

import (
	"encoding/json"
	"time"

	"backend/internal/model"

	"gorm.io/gorm"
)

// AuditLogFilter menyaring daftar log audit (BE-20). Nilai kosong berarti
// filter tersebut tidak dipakai.
type AuditLogFilter struct {
	Action     string
	ActorRole  string
	ActorEmail string
	TargetType string
	DateFrom   *time.Time
	DateTo     *time.Time // batas atas eksklusif
	Search     string
	Offset     int
	Limit      int
}

// AuditLogRow adalah satu baris hasil daftar log audit. ActorEmail diambil
// dari akun pelaku; kalau pelaku tidak dikenal (login gagal), nilainya diambil
// dari detail.email.
type AuditLogRow struct {
	ID          int64           `gorm:"column:id"`
	ActorUserID *int64          `gorm:"column:actor_user_id"`
	ActorEmail  string          `gorm:"column:actor_email"`
	ActorRole   *string         `gorm:"column:actor_role"`
	Action      string          `gorm:"column:action"`
	TargetType  *string         `gorm:"column:target_type"`
	TargetID    *int64          `gorm:"column:target_id"`
	Detail      json.RawMessage `gorm:"column:detail"`
	CreatedAt   time.Time       `gorm:"column:created_at"`
}

// AuditLogRepository mendefinisikan akses database untuk log audit.
type AuditLogRepository interface {
	Create(entry *model.AuditLog) error
	List(filter AuditLogFilter) ([]AuditLogRow, error)
	Count(filter AuditLogFilter) (int64, error)
}

type gormAuditLogRepository struct {
	db *gorm.DB
}

// NewAuditLogRepository membuat implementasi AuditLogRepository berbasis GORM.
func NewAuditLogRepository(db *gorm.DB) AuditLogRepository {
	return &gormAuditLogRepository{db: db}
}

// auditActorEmailExpr mengambil email pelaku. Baris login gagal tidak punya
// actor_user_id, jadi email dari isi form disimpan di detail.email. Nilai
// terakhir ” menjaga hasil tetap string saat kedua sumber kosong, supaya
// pemindaian baris lama tidak gagal karena NULL.
const auditActorEmailExpr = "COALESCE(`user`.email, JSON_UNQUOTE(JSON_EXTRACT(`auditlog`.detail, '$.email')), '')"

func (r *gormAuditLogRepository) Create(entry *model.AuditLog) error {
	return r.db.Create(entry).Error
}

func (r *gormAuditLogRepository) List(filter AuditLogFilter) ([]AuditLogRow, error) {
	var rows []AuditLogRow
	query := r.auditQuery(filter).
		Select(
			"`auditlog`.id, `auditlog`.actor_user_id, " + auditActorEmailExpr + " AS actor_email, " +
				"`auditlog`.actor_role, `auditlog`.action, `auditlog`.target_type, " +
				"`auditlog`.target_id, `auditlog`.detail, `auditlog`.created_at",
		).
		Order("`auditlog`.created_at DESC, `auditlog`.id DESC").
		Offset(filter.Offset).
		Limit(filter.Limit)

	if err := query.Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *gormAuditLogRepository) Count(filter AuditLogFilter) (int64, error) {
	var total int64
	err := r.auditQuery(filter).Count(&total).Error
	return total, err
}

func (r *gormAuditLogRepository) auditQuery(filter AuditLogFilter) *gorm.DB {
	query := r.db.
		Table("auditlog").
		Joins("LEFT JOIN `user` ON `user`.id = `auditlog`.actor_user_id")

	if filter.Action != "" {
		query = query.Where("`auditlog`.action = ?", filter.Action)
	}
	if filter.ActorRole != "" {
		query = query.Where("`auditlog`.actor_role = ?", filter.ActorRole)
	}
	if filter.TargetType != "" {
		query = query.Where("`auditlog`.target_type = ?", filter.TargetType)
	}
	if filter.DateFrom != nil {
		query = query.Where("`auditlog`.created_at >= ?", *filter.DateFrom)
	}
	if filter.DateTo != nil {
		query = query.Where("`auditlog`.created_at < ?", *filter.DateTo)
	}
	if filter.ActorEmail != "" {
		query = query.Where(auditActorEmailExpr+" LIKE ?", "%"+escapeLike(filter.ActorEmail)+"%")
	}
	if filter.Search != "" {
		query = query.Where(auditActorEmailExpr+" LIKE ?", "%"+escapeLike(filter.Search)+"%")
	}

	return query
}
