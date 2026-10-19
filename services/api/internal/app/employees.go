package app

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shivraje/platform/api/internal/auth"
	"github.com/shivraje/platform/api/internal/models"
	"gorm.io/gorm"
)

var employeeSorts = map[string]string{
	"employeeCode": "employee_code",
	"fullName":     "full_name",
	"mobile":       "mobile",
	"workerRole":   "worker_role",
	"createdAt":    "created_at",
}

var employeeSearchCols = []string{"employee_code", "full_name", "mobile", "worker_role"}

func (a *API) ListEmployees(c *gin.Context) {
	page := readPage(c, employeeSorts, "fullName", false)
	if c.Query("page") == "" && c.Query("pageSize") == "" {
		page.PageSize = 1000
	}
	filtered := a.employeesQuery(c, page, true)
	total, err := countRows(filtered)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	totalAll, err := countRows(a.employeesQuery(c, page, false))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var list []models.Employee
	if err := filtered.Order(page.order()).Offset(page.offset()).Limit(page.PageSize).Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	out := []gin.H{}
	for _, e := range list {
		out = append(out, gin.H{
			"id": e.ID, "employeeCode": e.EmployeeCode, "fullName": e.FullName, "mobile": e.Mobile,
			"workerRole": e.WorkerRole, "openingBalancePaise": e.OpeningBalancePaise, "isActive": e.IsActive,
			"createdAt": e.CreatedAt, "updatedAt": e.UpdatedAt, "createdBy": e.CreatedBy, "updatedBy": e.UpdatedBy,
		})
	}
	body := pageJSON(total, totalAll, page.Page, page.PageSize)
	body["employees"] = out
	c.JSON(http.StatusOK, body)
}

func (a *API) employeesQuery(c *gin.Context, page pageQuery, withSearch bool) *gorm.DB {
	q := a.db(c).Model(&models.Employee{})
	if withSearch {
		q = applySearch(q, employeeSearchCols, page.Q)
		q = applyColumnFilters(q, page.Columns)
	}
	return q
}

func (a *API) CreateEmployee(c *gin.Context) {
	var body struct {
		EmployeeCode string `json:"employeeCode"`
		FullName     string `json:"fullName"`
		Mobile       string `json:"mobile"`
		WorkerRole   string `json:"workerRole"`
		Password     string `json:"password"`
		UserRole     string `json:"userRole"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	body.EmployeeCode = strings.TrimSpace(body.EmployeeCode)
	body.Mobile = strings.TrimSpace(body.Mobile)
	if body.EmployeeCode == "" || body.FullName == "" || body.Mobile == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "employeeCode, fullName, mobile required"})
		return
	}
	if body.WorkerRole == "" {
		body.WorkerRole = "helper"
	}
	if body.UserRole == "" {
		switch body.WorkerRole {
		case "installer":
			body.UserRole = "installer"
		case "office":
			body.UserRole = "coordinator"
		default:
			body.UserRole = "helper"
		}
	}
	if body.Password == "" {
		body.Password = "ChangeMe@123"
	}
	hash, err := auth.HashPassword(body.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var emp models.Employee
	err = a.db(c).Transaction(func(tx *gorm.DB) error {
		u := models.User{
			EmployeeCode: body.EmployeeCode, Mobile: body.Mobile, PasswordHash: hash,
			FullName: body.FullName, Role: body.UserRole, IsActive: true,
		}
		if err := tx.Create(&u).Error; err != nil {
			return err
		}
		emp = models.Employee{
			UserID: &u.ID, EmployeeCode: body.EmployeeCode, FullName: body.FullName,
			Mobile: body.Mobile, WorkerRole: body.WorkerRole, IsActive: true,
		}
		return tx.Create(&emp).Error
	})
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "duplicate mobile or employee code"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": emp.ID})
}

func (a *API) UpdateEmployee(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body employeeBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if err := a.updateEmployee(c, id, body); err != nil {
		status := http.StatusBadRequest
		if err.Error() == "not found" {
			status = http.StatusNotFound
		}
		if strings.Contains(err.Error(), "duplicate") {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id})
}

func (a *API) DeleteEmployee(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := a.deleteEmployee(c, id); err != nil {
		writeDeleteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (a *API) DeleteEmployees(c *gin.Context) {
	ids, ok := bindIDs(c)
	if !ok {
		return
	}
	deleted, failures := 0, []gin.H{}
	for _, id := range ids {
		if err := a.deleteEmployee(c, id); err != nil {
			failures = append(failures, gin.H{"id": id, "error": err.Error()})
			continue
		}
		deleted++
	}
	c.JSON(http.StatusOK, gin.H{"deleted": deleted, "errors": failures})
}

type employeeBody struct {
	EmployeeCode string `json:"employeeCode"`
	FullName     string `json:"fullName"`
	Mobile       string `json:"mobile"`
	WorkerRole   string `json:"workerRole"`
}

func (a *API) updateEmployee(c *gin.Context, id uuid.UUID, body employeeBody) error {
	body.EmployeeCode = strings.TrimSpace(body.EmployeeCode)
	body.FullName = strings.TrimSpace(body.FullName)
	body.Mobile = strings.TrimSpace(body.Mobile)
	if body.EmployeeCode == "" || body.FullName == "" || body.Mobile == "" {
		return errf("employeeCode, fullName, mobile required")
	}
	if body.WorkerRole == "" {
		body.WorkerRole = "helper"
	}
	var emp models.Employee
	if err := a.db(c).First(&emp, "id = ?", id).Error; err != nil {
		return errf("not found")
	}
	return a.db(c).Transaction(func(tx *gorm.DB) error {
		emp.EmployeeCode = body.EmployeeCode
		emp.FullName = body.FullName
		emp.Mobile = body.Mobile
		emp.WorkerRole = body.WorkerRole
		if err := tx.Save(&emp).Error; err != nil {
			return errf("duplicate mobile or employee code")
		}
		if emp.UserID != nil {
			role := userRoleFor(body.WorkerRole)
			if err := tx.Model(&models.User{}).Where("id = ?", *emp.UserID).Updates(map[string]any{
				"employee_code": body.EmployeeCode,
				"full_name":     body.FullName,
				"mobile":        body.Mobile,
				"role":          role,
			}).Error; err != nil {
				return errf("duplicate mobile or employee code")
			}
		}
		return nil
	})
}

func (a *API) deleteEmployee(c *gin.Context, id uuid.UUID) error {
	actor := auth.MustUser(c)
	var emp models.Employee
	if err := a.db(c).First(&emp, "id = ?", id).Error; err != nil {
		return errf("not found")
	}
	if emp.UserID != nil && *emp.UserID == actor.ID {
		return errf("you cannot delete your own account")
	}
	if err := employeeBlocked(a.db(c), id); err != nil {
		return err
	}
	return a.db(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&models.Employee{}, "id = ?", id).Error; err != nil {
			return err
		}
		if emp.UserID != nil {
			if err := tx.Where("user_id = ?", *emp.UserID).Delete(&models.RefreshSession{}).Error; err != nil {
				return err
			}
			if err := tx.Delete(&models.User{}, "id = ?", *emp.UserID).Error; err != nil {
				return errf("employee is still linked to other records")
			}
		}
		return nil
	})
}

func employeeBlocked(db *gorm.DB, id uuid.UUID) error {
	checks := []struct {
		model any
		label string
	}{
		{&models.AssignmentWorker{}, "assignments"},
		{&models.LedgerEntry{}, "ledger entries"},
		{&models.Payment{}, "payments"},
		{&models.EarningLine{}, "earnings"},
	}
	for _, check := range checks {
		var n int64
		if err := db.Model(check.model).Where("employee_id = ?", id).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return errf("employee has " + check.label + " and cannot be deleted")
		}
	}
	return nil
}

func userRoleFor(workerRole string) string {
	switch workerRole {
	case "installer":
		return "installer"
	case "office":
		return "coordinator"
	default:
		return "helper"
	}
}
