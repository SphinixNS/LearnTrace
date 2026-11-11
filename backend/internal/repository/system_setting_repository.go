package repository

import (
	"errors"
	"time"

	"backend/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrAdminProfileNotFound = errors.New("profil admin tidak ditemukan")

// SystemSettingRepository menyimpan dan membaca pengaturan sistem (BE-19).
// Nilai disimpan sebagai baris key/value pada tabel SystemSetting.
type SystemSettingRepository interface {
	// GetAll mengembalikan seluruh baris pengaturan yang ada.
	GetAll() ([]model.SystemSetting, error)

	// Save menulis (upsert) sekumpulan baris pengaturan sekaligus.
	Save(settings []model.SystemSetting) error

	// GetAdminByUserID mencari profil admin pemilik akun dengan ID user
	// tertentu, dipakai untuk menentukan updated_by saat admin menyimpan.
	GetAdminByUserID(userID int64) (*model.Admin, error)

	// GetAdminByID mencari profil admin dengan ID primary key-nya, dipakai
	// untuk menampilkan updated_by_name dari kolom SystemSetting.updated_by.
	GetAdminByID(id int64) (*model.Admin, error)
}

type gormSystemSettingRepository struct {
	db *gorm.DB
}

// NewSystemSettingRepository membuat repository pengaturan sistem berbasis GORM.
func NewSystemSettingRepository(db *gorm.DB) SystemSettingRepository {
	return &gormSystemSettingRepository{db: db}
}

// GetAll mengembalikan seluruh baris SystemSetting.
func (r *gormSystemSettingRepository) GetAll() ([]model.SystemSetting, error) {
	var rows []model.SystemSetting
	err := r.db.Find(&rows).Error
	return rows, err
}

// Save menulis setiap baris: dibuat bila belum ada, diperbarui bila sudah.
// Key adalah primary key tabel, jadi tidak ada baris dobel. Upser dilakukan
// satu statement per baris (ON DUPLICATE KEY UPDATE) supaya dua simpanan
// bersamaan tidak saling menjatuhkan dengan 500.
func (r *gormSystemSettingRepository) Save(settings []model.SystemSetting) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, setting := range settings {
			if err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "key"}},
				DoUpdates: clause.Assignments(map[string]interface{}{
					"value":      setting.Value,
					"is_secret":  setting.IsSecret,
					"updated_by": setting.UpdatedBy,
					"updated_at": setting.UpdatedAt,
				}),
			}).Create(&setting).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetAdminByUserID mencari profil admin dari ID akun user-nya.
func (r *gormSystemSettingRepository) GetAdminByUserID(userID int64) (*model.Admin, error) {
	var admin model.Admin
	err := r.db.Where("user_id = ?", userID).First(&admin).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAdminProfileNotFound
	}
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

// GetAdminByID mencari profil admin berdasarkan primary key-nya.
func (r *gormSystemSettingRepository) GetAdminByID(id int64) (*model.Admin, error) {
	var admin model.Admin
	err := r.db.First(&admin, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAdminProfileNotFound
	}
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

// GetSettingAsString membaca satu kunci pengaturan dari database dan
// mengembalikan nilai, waktu perubahan, dan admin pengubah (jika ada).
// Dipakai repo lain yang butuh satu nilai pengaturan tanpa lewat service.
func GetSettingAsString(db *gorm.DB, key string) (value string, updatedAt *time.Time, updatedBy *int64, found bool, err error) {
	var row model.SystemSetting
	result := db.Where("`key` = ?", key).Limit(1).Find(&row)
	if result.Error != nil {
		return "", nil, nil, false, result.Error
	}
	if result.RowsAffected == 0 {
		return "", nil, nil, false, nil
	}
	at := row.UpdatedAt
	return row.Value, &at, row.UpdatedBy, true, nil
}
