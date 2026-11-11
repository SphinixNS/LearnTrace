package repository_test

import (
	"testing"
	"time"

	"backend/internal/model"
	"backend/internal/repository"

	"gorm.io/gorm"
)

// Test repo ini memakai MySQL sungguhan (helper newIntegrationDB) karena yang
// diuji adalah upsert ke kolom `key` (primary key), FK updated_by, dan perilaku
// Find/RowsAffected — semuanya tidak tertangkap oleh mock di test service.
func TestSystemSettingRepository_SaveGetAll_Integration(t *testing.T) {
	db := newIntegrationDB(t)
	repo := repository.NewSystemSettingRepository(db)

	adminID, adminUserID := seedSystemSettingAdmin(t, db)

	// Simpan pertama = membuat baris baru.
	now := time.Now()
	first := []model.SystemSetting{
		{Key: "ai_base_url", Value: "https://lama.test/api/v1", UpdatedBy: &adminID, UpdatedAt: now},
		{Key: "ai_api_key", Value: "enc:v1:demo", IsSecret: true, UpdatedBy: &adminID, UpdatedAt: now},
	}
	if err := repo.Save(first); err != nil {
		t.Fatalf("Save pertama harus berhasil: %v", err)
	}

	rows, err := repo.GetAll()
	if err != nil {
		t.Fatalf("GetAll harus berhasil: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("harus ada 2 baris, dapat %d", len(rows))
	}

	// Simpan kedua = memperbarui baris yang ada, bukan menambah.
	later := now.Add(2 * time.Minute)
	second := []model.SystemSetting{
		{Key: "ai_base_url", Value: "https://baru.test/api/v1", UpdatedBy: &adminID, UpdatedAt: later},
	}
	if err := repo.Save(second); err != nil {
		t.Fatalf("Save kedua harus berhasil (upsert): %v", err)
	}

	rows, err = repo.GetAll()
	if err != nil {
		t.Fatalf("GetAll kedua harus berhasil: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("upsert tidak boleh menambah baris, dapat %d baris", len(rows))
	}
	for _, row := range rows {
		if row.Key != "ai_base_url" {
			continue
		}
		if row.Value != "https://baru.test/api/v1" {
			t.Errorf("nilai harus diperbarui, dapat %q", row.Value)
		}
		if row.UpdatedBy == nil || *row.UpdatedBy != adminID {
			t.Errorf("updated_by harus terisi admin %d", adminID)
		}
	}

	// is_secret ikut diperbarui oleh upsert.
	toggle := []model.SystemSetting{{Key: "ai_api_key", Value: "plaintext-baru", UpdatedBy: &adminID, UpdatedAt: later}}
	if err := repo.Save(toggle); err != nil {
		t.Fatalf("Save ketiga harus berhasil: %v", err)
	}
	value, _, _, found, err := repository.GetSettingAsString(db, "ai_api_key")
	if err != nil || !found {
		t.Fatalf("GetSettingAsString harus menemukan ai_api_key: found=%v err=%v", found, err)
	}
	if value != "plaintext-baru" {
		t.Errorf("nilai ai_api_key harus diperbarui, dapat %q", value)
	}

	if _, _, _, found, _ := repository.GetSettingAsString(db, "kunci-tidak-ada"); found {
		t.Errorf("kunci yang tidak ada harusnya not found")
	}

	// Lookup admin lewat user_id maupun id.
	admin, err := repo.GetAdminByUserID(adminUserID)
	if err != nil {
		t.Fatalf("GetAdminByUserID harus berhasil: %v", err)
	}
	byID, err := repo.GetAdminByID(admin.ID)
	if err != nil || byID.ID != admin.ID {
		t.Fatalf("GetAdminByID harus menemukan admin yang sama: %v", err)
	}
	if _, err := repo.GetAdminByID(99999); err != repository.ErrAdminProfileNotFound {
		t.Fatalf("admin yang tidak ada harusnya ErrAdminProfileNotFound, dapat %v", err)
	}
}

// seedSystemSettingAdmin membuat akun admin untuk FK updated_by dan
// mengembalikan (id profil admin, user id akunnya).
func seedSystemSettingAdmin(t *testing.T, db *gorm.DB) (int64, int64) {
	t.Helper()

	user := model.User{
		Email:        "admin-settings@learntrace.test",
		PasswordHash: "x",
		Role:         "admin",
		IsActive:     true,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("gagal membuat user admin: %v", err)
	}
	admin := model.Admin{UserID: user.ID, Name: "Admin Pengaturan"}
	if err := db.Create(&admin).Error; err != nil {
		t.Fatalf("gagal membuat profil admin: %v", err)
	}
	return admin.ID, user.ID
}
