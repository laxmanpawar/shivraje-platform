package app

import (
	"fmt"
	"log"
	"strings"

	"github.com/shivraje/platform/api/internal/auth"
	"github.com/shivraje/platform/api/internal/models"
	"github.com/shivraje/platform/api/internal/store"
	"gorm.io/gorm"
)

type SeedAdmin struct {
	EmployeeCode string
	Mobile       string
	FullName     string
	Password     string
}

func Seed(st *store.Store, admin SeedAdmin) error {
	var n int64
	if err := st.DB.Model(&models.User{}).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	if strings.TrimSpace(admin.EmployeeCode) == "" || strings.TrimSpace(admin.Mobile) == "" ||
		strings.TrimSpace(admin.FullName) == "" || len(admin.Password) < 12 {
		return fmt.Errorf("SEED requires SEED_ADMIN_CODE, SEED_ADMIN_MOBILE, SEED_ADMIN_NAME, and a SEED_ADMIN_PASSWORD of at least 12 characters")
	}
	hash, err := auth.HashPassword(admin.Password)
	if err != nil {
		return err
	}
	err = st.DB.Transaction(func(tx *gorm.DB) error {
		owner := models.User{
			EmployeeCode: admin.EmployeeCode, Mobile: admin.Mobile, PasswordHash: hash,
			FullName: admin.FullName, Role: "admin", IsActive: true,
		}
		if err := tx.Create(&owner).Error; err != nil {
			return err
		}
		if err := tx.Create(&models.Employee{
			UserID: &owner.ID, EmployeeCode: admin.EmployeeCode, FullName: admin.FullName,
			Mobile: admin.Mobile, WorkerRole: "office", IsActive: true,
		}).Error; err != nil {
			return err
		}

		tpl := models.RateTemplate{Name: "Standard 2026"}
		if err := tx.Create(&tpl).Error; err != nil {
			return err
		}
		ver := models.RateTemplateVersion{TemplateID: tpl.ID, Version: 1, IsCurrent: true}
		if err := tx.Create(&ver).Error; err != nil {
			return err
		}
		for _, r := range []models.RateTemplateCapacityRule{
			{VersionID: ver.ID, Capacity: "3HP", SitePoolPaise: 230000, HelperSharePaise: 50000},
			{VersionID: ver.ID, Capacity: "5HP", SitePoolPaise: 280000, HelperSharePaise: 65000},
			{VersionID: ver.ID, Capacity: "7.5HP", SitePoolPaise: 330000, HelperSharePaise: 80000},
			{VersionID: ver.ID, Capacity: "10HP", SitePoolPaise: 380000, HelperSharePaise: 95000},
		} {
			rule := r
			if err := tx.Create(&rule).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	log.Printf("seeded initial admin account %q", admin.EmployeeCode)
	return nil
}
