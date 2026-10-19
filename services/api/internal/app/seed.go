package app

import (
	"log"

	"github.com/shivraje/platform/api/internal/auth"
	"github.com/shivraje/platform/api/internal/models"
	"github.com/shivraje/platform/api/internal/store"
	"gorm.io/gorm"
)

func Seed(st *store.Store) error {
	var n int64
	if err := st.DB.Model(&models.User{}).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	hash, err := auth.HashPassword("ChangeMe@123")
	if err != nil {
		return err
	}
	err = st.DB.Transaction(func(tx *gorm.DB) error {
		owner := models.User{
			EmployeeCode: "ADMIN", Mobile: "9999999999", PasswordHash: hash,
			FullName: "Shivraje Owner", Role: "owner", IsActive: true,
		}
		if err := tx.Create(&owner).Error; err != nil {
			return err
		}
		if err := tx.Create(&models.Employee{
			UserID: &owner.ID, EmployeeCode: "ADMIN", FullName: "Shivraje Owner",
			Mobile: "9999999999", WorkerRole: "office", IsActive: true,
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
	log.Println("seeded owner ADMIN / 9999999999 password ChangeMe@123")
	return nil
}
