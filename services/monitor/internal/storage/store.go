// Package storage, analiz sonuclarinin PostgreSQL'e (gorm uzerinden)
// kalici olarak yazilmasini saglar. Baglanti opsiyoneldir: yapilandirma
// kapaliysa veya DB erisilemezse servis veritabanisiz calismaya devam eder.
package storage

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"cryptoradar/monitor/internal/config"
)

// Store, veritabani islemlerini kapsuller.
type Store struct {
	db     *gorm.DB
	logger *slog.Logger
}

// New, PostgreSQL'e baglanir, semayi migrate eder ve hazir bir Store doner.
// Baglanti kurulamazsa hata doner; cagiran taraf bunu "persistence kapali"
// olarak ele alabilir (graceful degrade).
func New(cfg config.DatabaseConfig, logger *slog.Logger) (*Store, error) {
	gormCfg := &gorm.Config{
		// gorm'un kendi gurultusunu kisariz; hatalari biz slog ile loglariz.
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	}

	db, err := gorm.Open(postgres.Open(cfg.DSN()), gormCfg)
	if err != nil {
		return nil, fmt.Errorf("postgres baglantisi kurulamadi: %w", err)
	}

	// Baglanti havuzu ayarlari (uzun omurlu servis icin makul varsayilanlar).
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("sql.DB elde edilemedi: %w", err)
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Erisilebilirligi dogrula (DSN yanlissa burada anlariz).
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("postgres ping basarisiz: %w", err)
	}

	store := &Store{db: db, logger: logger}
	if err := store.migrate(); err != nil {
		return nil, err
	}

	logger.Info("PostgreSQL baglantisi hazir", "db", cfg.Name, "host", cfg.Host)
	return store, nil
}

// migrate, semayi gorm AutoMigrate ile gunceller (tablo/sutun/index).
func (s *Store) migrate() error {
	if err := s.db.AutoMigrate(&AnalysisRecord{}, &PriceAlertRecord{}, &WatchlistEntry{}); err != nil {
		return fmt.Errorf("migration basarisiz: %w", err)
	}
	return nil
}

// Save, bir analiz kaydini veritabanina yazar.
func (s *Store) Save(ctx context.Context, rec *AnalysisRecord) error {
	if err := s.db.WithContext(ctx).Create(rec).Error; err != nil {
		return fmt.Errorf("kayit yazilamadi: %w", err)
	}
	return nil
}

// Latest, en son eklenen n kaydi (yeniden eskiye) doner. Dogrulama ve
// ileride panel/API icin kullanisli.
func (s *Store) Latest(n int) ([]AnalysisRecord, error) {
	var recs []AnalysisRecord
	if err := s.db.Order("created_at DESC").Limit(n).Find(&recs).Error; err != nil {
		return nil, fmt.Errorf("kayitlar okunamadi: %w", err)
	}
	return recs, nil
}

// Close, alttaki baglantiyi temiz kapatir.
func (s *Store) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
