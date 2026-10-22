package store

import (
	"fmt"
	"strings"

	"github.com/glebarez/sqlite"
	"github.com/shivraje/platform/api/internal/config"
	"github.com/shivraje/platform/api/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Store struct {
	DB *gorm.DB
}

func Connect(cfg config.Config) (*Store, error) {
	dial, err := dialect(cfg)
	if err != nil {
		return nil, err
	}
	db, err := gorm.Open(dial, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(models.All()...); err != nil {
		return nil, fmt.Errorf("automigrate: %w", err)
	}
	if err := syncUserRoleConstraint(db); err != nil {
		return nil, fmt.Errorf("user role constraint: %w", err)
	}
	for _, index := range []struct {
		model any
		name  string
	}{
		{&models.AssignmentWorker{}, "idx_assign_emp"},
		{&models.EarningLine{}, "idx_batch_emp"},
	} {
		if db.Migrator().HasIndex(index.model, index.name) {
			if err := db.Migrator().DropIndex(index.model, index.name); err != nil {
				return nil, fmt.Errorf("drop legacy index %s: %w", index.name, err)
			}
		}
	}
	if err := RetireLegacyColumns(db); err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	return &Store{DB: db}, nil
}

func syncUserRoleConstraint(db *gorm.DB) error {
	if db.Dialector.Name() != "postgres" {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check").Error; err != nil {
			return err
		}
		return tx.Exec(`
			ALTER TABLE users
			ADD CONSTRAINT users_role_check
			CHECK (role IN ('admin', 'owner', 'coordinator', 'accountant', 'installer', 'helper'))
		`).Error
	})
}

func dialect(cfg config.Config) (gorm.Dialector, error) {
	driver := strings.ToLower(strings.TrimSpace(cfg.DBDriver))
	dsn := cfg.DatabaseURL
	switch driver {
	case "sqlite", "sqlite3":
		if dsn == "" {
			dsn = "file:shivraje.db?cache=shared&_pragma=foreign_keys(1)"
		}
		return sqlite.Open(dsn), nil
	case "postgres", "postgresql", "":
		if dsn == "" {
			return nil, fmt.Errorf("DATABASE_URL is required for postgres")
		}
		return postgres.Open(dsn), nil
	default:
		return nil, fmt.Errorf("unsupported DB_DRIVER %q (use postgres or sqlite)", cfg.DBDriver)
	}
}

func (s *Store) Close() error {
	sqlDB, err := s.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
