package store

import (
	"github.com/shivraje/platform/api/internal/models"
	"github.com/shivraje/platform/api/internal/platform"
	"gorm.io/gorm"
)

// RetireLegacyColumns copies old pump fields into pump_capacity, then drops
// soft-delete and the replaced pump columns left by earlier builds.
func RetireLegacyColumns(db *gorm.DB) error {
	m := db.Migrator()
	if m.HasColumn("sites", "capacity_canonical") {
		if err := db.Exec(`UPDATE sites SET pump_capacity = capacity_canonical WHERE pump_capacity IS NULL OR pump_capacity = ''`).Error; err != nil {
			return err
		}
	}
	if m.HasColumn("sites", "pump_load_raw") {
		if err := db.Exec(`UPDATE sites SET pump_capacity = pump_load_raw WHERE pump_capacity IS NULL OR pump_capacity = ''`).Error; err != nil {
			return err
		}
	}
	var sites []models.Site
	if err := db.Find(&sites).Error; err != nil {
		return err
	}
	for _, s := range sites {
		next := platform.CanonicalCapacity(s.PumpCapacity)
		if next == s.PumpCapacity {
			continue
		}
		if err := db.Model(&models.Site{}).Where("id = ?", s.ID).Update("pump_capacity", next).Error; err != nil {
			return err
		}
	}
	for _, col := range []string{"pump_load_raw", "capacity_canonical"} {
		if m.HasColumn("sites", col) {
			if err := m.DropColumn("sites", col); err != nil {
				return err
			}
		}
	}
	for _, model := range models.All() {
		stmt := &gorm.Statement{DB: db}
		if err := stmt.Parse(model); err != nil {
			return err
		}
		if m.HasColumn(stmt.Schema.Table, "deleted_at") {
			if err := m.DropColumn(stmt.Schema.Table, "deleted_at"); err != nil {
				return err
			}
		}
	}
	return nil
}
