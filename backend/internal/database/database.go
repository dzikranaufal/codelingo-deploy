package database

import (
	"fmt"
	"log"

	"codelingo/backend/internal/config"
	"codelingo/backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect membuka koneksi ke PostgreSQL (Supabase atau PostgreSQL lokal).
// Database harus sudah ada; skema dibuat oleh Migrate.
func Connect(cfg config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN: cfg.DSN(),
		// Wajib true untuk Transaction pooler Supabase (port 6543).
		PreferSimpleProtocol: cfg.DBSimpleProtocol,
	}), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetime)
	return db, nil
}

// Migrate membuat/menyesuaikan tabel dari struct model.
// AutoMigrate hanya menambah tabel, kolom, index, dan constraint;
// tidak menghapus kolom atau data yang sudah ada.
//
// Khusus users.email_verified_at: saat kolom ini baru dibuat pada tabel users yang sudah
// berisi akun, semua akun lama ditandai terverifikasi (pada created_at) agar tidak
// terkunci oleh fitur verifikasi email. Penambahan kolom dan penandaan dilakukan dalam
// satu transaksi, jadi tidak mungkin kolom ada tetapi akun lama belum ditandai, dan
// akun baru yang belum terverifikasi tidak pernah ikut ditandai pada migrasi berikutnya.
func Migrate(db *gorm.DB) error {
	m := db.Migrator()
	backfillVerified := m.HasTable("users") && !m.HasColumn("users", "email_verified_at")

	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.AutoMigrate(models.All()...); err != nil {
			return err
		}
		if !backfillVerified {
			return nil
		}
		res := tx.Model(&models.User{}).
			Where("email_verified_at IS NULL").
			UpdateColumn("email_verified_at", gorm.Expr("COALESCE(created_at, NOW())"))
		if res.Error != nil {
			return res.Error
		}
		log.Printf("migrasi: %d akun lama ditandai email terverifikasi", res.RowsAffected)
		return nil
	})
}

// EnableRLS mengaktifkan Row Level Security pada semua tabel model, tanpa policy.
// Di Supabase, tabel schema public bisa diakses lewat Data API (PostgREST)
// memakai anon key; tanpa RLS siapa pun yang memegang key itu dapat membaca
// tabel users (termasuk hash password). Backend Go terhubung sebagai role
// postgres yang melewati RLS, jadi tidak terpengaruh. Aman dijalankan berulang.
func EnableRLS(db *gorm.DB) error {
	for _, m := range models.All() {
		stmt := &gorm.Statement{DB: db}
		if err := stmt.Parse(m); err != nil {
			return fmt.Errorf("parse model: %w", err)
		}
		table := stmt.Schema.Table
		if err := db.Exec(`ALTER TABLE "` + table + `" ENABLE ROW LEVEL SECURITY`).Error; err != nil {
			return fmt.Errorf("aktifkan RLS pada %s: %w", table, err)
		}
	}
	return nil
}
