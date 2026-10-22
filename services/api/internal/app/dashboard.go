package app

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shivraje/platform/api/internal/models"
)

func (a *API) Dashboard(c *gin.Context) {
	type row struct {
		Status string
		Count  int
	}
	var grouped []row
	if err := a.db(c).Model(&models.Site{}).Select("status, count(*) as count").Group("status").Scan(&grouped).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	counts := map[string]int{}
	total := 0
	for _, g := range grouped {
		counts[g.Status] = g.Count
		total += g.Count
	}
	var delayed int64
	_ = a.db(c).Model(&models.Site{}).
		Where("COALESCE(aging,0) >= ? AND status NOT IN ?", 3, []string{"APPROVED", "CANCELLED"}).
		Count(&delayed)

	var employees []models.Employee
	_ = a.db(c).Where("worker_role IN ?", []string{"installer", "helper"}).Order("full_name").Find(&employees).Error
	workforce := []gin.H{}
	for _, e := range employees {
		var assigned int64
		a.db(c).Model(&models.AssignmentWorker{}).
			Joins("JOIN assignments ON assignments.id = assignment_workers.assignment_id").
			Where("assignment_workers.employee_id = ? AND assignments.status IN ?", e.ID, []string{"ACTIVE", "APPROVED", "COMPLETED"}).
			Distinct("assignments.id").
			Count(&assigned)
		var done int64
		a.db(c).Model(&models.AssignmentWorker{}).
			Joins("JOIN assignments ON assignments.id = assignment_workers.assignment_id").
			Joins("JOIN sites ON sites.id = assignments.site_id").
			Where("assignment_workers.employee_id = ? AND sites.status = ?", e.ID, "APPROVED").
			Distinct("assignments.id").
			Count(&done)
		var paid int64
		a.db(c).Model(&models.LedgerEntry{}).
			Where("employee_id = ? AND entry_type = ?", e.ID, "PAYMENT").
			Select("COALESCE(SUM(amount_paise),0)").Scan(&paid)
		var earned int64
		a.db(c).Model(&models.LedgerEntry{}).
			Where("employee_id = ? AND entry_type = ?", e.ID, "EARNING").
			Select("COALESCE(SUM(amount_paise),0)").Scan(&earned)
		var ledgerSum int64
		a.db(c).Model(&models.LedgerEntry{}).
			Where("employee_id = ?", e.ID).
			Select("COALESCE(SUM(amount_paise),0)").Scan(&ledgerSum)
		workforce = append(workforce, gin.H{
			"id": e.ID, "fullName": e.FullName, "assigned": assigned, "completed": done,
			"earnedPaise": earned, "paidPaise": paid, "balancePaise": e.OpeningBalancePaise + ledgerSum,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"totalSites": total, "byStatus": counts, "delayed": delayed,
		"unassigned": counts["UNASSIGNED"], "assigned": counts["ASSIGNED"],
		"inProgress": counts["IN_PROGRESS"], "blocked": counts["BLOCKED"],
		"completed": counts["COMPLETED"], "approved": counts["APPROVED"],
		"awaitingApproval": counts["COMPLETED"], "workforce": workforce,
	})
}

func (a *API) ReportsEarnings(c *gin.Context) {
	var employees []models.Employee
	if err := a.db(c).Where("worker_role IN ?", []string{"installer", "helper"}).Order("full_name").Find(&employees).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	list := []gin.H{}
	for _, e := range employees {
		var earned, paid, total int64
		a.db(c).Model(&models.LedgerEntry{}).Where("employee_id = ? AND entry_type = ?", e.ID, "EARNING").Select("COALESCE(SUM(amount_paise),0)").Scan(&earned)
		a.db(c).Model(&models.LedgerEntry{}).Where("employee_id = ? AND entry_type = ?", e.ID, "PAYMENT").Select("COALESCE(SUM(amount_paise),0)").Scan(&paid)
		a.db(c).Model(&models.LedgerEntry{}).Where("employee_id = ?", e.ID).Select("COALESCE(SUM(amount_paise),0)").Scan(&total)
		list = append(list, gin.H{
			"fullName": e.FullName, "employeeCode": e.EmployeeCode,
			"earnedPaise": earned, "paidPaise": paid, "balancePaise": e.OpeningBalancePaise + total,
		})
	}
	c.JSON(http.StatusOK, gin.H{"rows": list})
}
