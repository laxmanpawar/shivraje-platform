package app

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shivraje/platform/api/internal/auth"
	"github.com/shivraje/platform/api/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (a *API) WagePreview(c *gin.Context) {
	var body struct {
		TemplateVersionID string   `json:"templateVersionId"`
		Capacity          string   `json:"capacity"`
		InstallerCount    int      `json:"installerCount"`
		HelperIDs         []string `json:"helperIds"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	vid, err := uuid.Parse(body.TemplateVersionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid templateVersionId"})
		return
	}
	pool, share, err := a.rule(c, vid, body.Capacity)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	n := len(uniqueUUIDs(body.HelperIDs))
	helperTotal := share * int64(n)
	installer := pool - helperTotal
	if installer < 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": "helper total exceeds site pool", "sitePoolPaise": pool,
			"helperSharePaise": share, "helperCount": n, "helperTotalPaise": helperTotal,
		})
		return
	}
	installerCount := body.InstallerCount
	if installerCount < 1 {
		installerCount = 1
	}
	c.JSON(http.StatusOK, gin.H{
		"sitePoolPaise": pool, "helperSharePaise": share, "helperCount": n,
		"helperTotalPaise": helperTotal, "installerEarningPaise": installer,
		"installerCount": installerCount, "installerSharePaise": installer / int64(installerCount),
		"installerShareRemainderPaise": installer % int64(installerCount),
		"estimated":                    true,
	})
}

func (a *API) AssignSite(c *gin.Context) {
	u := auth.MustUser(c)
	siteID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body struct {
		TemplateVersionID string   `json:"templateVersionId"`
		InstallerID       string   `json:"installerId"`
		InstallerIDs      []string `json:"installerIds"`
		InstallerEarnings []int64  `json:"installerEarningsPaise"`
		HelperIDs         []string `json:"helperIds"`
		HelperEarnings    []int64  `json:"helperEarningsPaise"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	installerInputs := body.InstallerIDs
	if len(installerInputs) == 0 && strings.TrimSpace(body.InstallerID) != "" {
		installerInputs = []string{body.InstallerID}
	}
	installers, err := parseUUIDList(installerInputs)
	if err != nil || len(installers) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "at least one valid installerId is required"})
		return
	}
	vid, err := uuid.Parse(body.TemplateVersionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "templateVersionId required"})
		return
	}
	helpers, err := parseUUIDList(body.HelperIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid helperIds"})
		return
	}

	var out gin.H
	err = a.db(c).Transaction(func(tx *gorm.DB) error {
		var site models.Site
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&site, "id = ?", siteID).Error; err != nil {
			return errf("site not found")
		}
		switch site.Status {
		case "APPROVED", "IN_PROGRESS", "BLOCKED":
			return errf("cannot reassign a site that is already in progress, blocked, or approved")
		}
		for _, workerID := range append(append([]uuid.UUID{}, installers...), helpers...) {
			var employee models.Employee
			if err := tx.Where("id = ? AND is_active = ?", workerID, true).First(&employee).Error; err != nil {
				return errf("select active employees only")
			}
		}
		cap := site.PumpCapacity
		if cap == "" {
			return errf("site is missing pump capacity")
		}
		var rule models.RateTemplateCapacityRule
		if err := tx.Where("version_id = ? AND capacity = ?", vid, cap).First(&rule).Error; err != nil {
			return errf("no rate rule for capacity " + cap)
		}
		helperShares := make([]int64, len(helpers))
		for i := range helperShares {
			helperShares[i] = rule.HelperSharePaise
		}
		if body.HelperEarnings != nil {
			if len(body.HelperEarnings) != len(helpers) {
				return errf("helper earnings must match helper count")
			}
			helperShares = append([]int64(nil), body.HelperEarnings...)
		}
		var helperTotal int64
		for _, earning := range helperShares {
			if earning < 0 {
				return errf("helper earnings cannot be negative")
			}
			helperTotal += earning
		}
		if helperTotal > rule.SitePoolPaise {
			return errf("helper total exceeds site pool")
		}
		installerEarn := rule.SitePoolPaise - helperTotal
		installerShares := splitEarning(installerEarn, len(installers))
		if body.InstallerEarnings != nil {
			if len(body.InstallerEarnings) != len(installers) {
				return errf("installer earnings must match installer count")
			}
			installerShares = append([]int64(nil), body.InstallerEarnings...)
		}
		var actualInstallerEarn int64
		for _, earning := range installerShares {
			if earning < 0 {
				return errf("installer earnings cannot be negative")
			}
			actualInstallerEarn += earning
		}
		if actualInstallerEarn > installerEarn {
			return errf("installer earnings exceed the available installer share")
		}
		if err := tx.Model(&models.Assignment{}).Where("site_id = ? AND status = ?", siteID, "ACTIVE").Update("status", "CANCELLED").Error; err != nil {
			return err
		}
		var maxVer int
		if err := tx.Model(&models.Assignment{}).Where("site_id = ?", siteID).Select("COALESCE(MAX(version),0)").Scan(&maxVer).Error; err != nil {
			return err
		}
		asg := models.Assignment{
			SiteID: siteID, Version: maxVer + 1, Status: "ACTIVE", RateTemplateVersionID: vid,
			Capacity: cap, SitePoolPaise: rule.SitePoolPaise, HelperSharePaise: rule.HelperSharePaise,
			InstallerEarningPaise: actualInstallerEarn, HelperCount: len(helpers),
		}
		if err := tx.Create(&asg).Error; err != nil {
			return err
		}
		for i, installerID := range installers {
			if err := tx.Create(&models.AssignmentWorker{
				AssignmentID: asg.ID, EmployeeID: installerID, Role: "INSTALLER", EarningPaise: installerShares[i],
			}).Error; err != nil {
				return errf("invalid installer")
			}
		}
		for i, h := range helpers {
			if err := tx.Create(&models.AssignmentWorker{
				AssignmentID: asg.ID, EmployeeID: h, Role: "HELPER", EarningPaise: helperShares[i],
			}).Error; err != nil {
				return errf("invalid or duplicate helper")
			}
		}
		if err := transition(tx, &site, "ASSIGNED", "assigned team"); err != nil {
			return err
		}
		out = gin.H{
			"assignmentId": asg.ID, "version": asg.Version, "sitePoolPaise": rule.SitePoolPaise,
			"installerEarningPaise": actualInstallerEarn, "installerCount": len(installers),
			"installerSharePaise": installerShares[0],
			"helperSharePaise":    rule.HelperSharePaise, "helperCount": len(helpers),
		}
		_ = u
		return nil
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

func (a *API) StartSite(c *gin.Context) {
	a.fieldTransition(c, "ASSIGNED", "IN_PROGRESS", "START", false, true)
}
func (a *API) BlockSite(c *gin.Context) {
	a.fieldTransition(c, "IN_PROGRESS", "BLOCKED", "BLOCK", true, false)
}
func (a *API) ResumeSite(c *gin.Context) {
	a.fieldTransition(c, "BLOCKED", "IN_PROGRESS", "RESUME", true, false)
}
func (a *API) CompleteSite(c *gin.Context) {
	a.fieldTransition(c, "IN_PROGRESS", "COMPLETED", "COMPLETE", false, true)
}

func (a *API) RejectSite(c *gin.Context) {
	if !auth.IsAdmin(auth.MustUser(c).Role) {
		c.JSON(http.StatusForbidden, gin.H{"error": "only owner can reject"})
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	if strings.TrimSpace(body.Reason) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reason required"})
		return
	}
	c.Set("rejectReason", body.Reason)
	a.fieldTransition(c, "COMPLETED", "IN_PROGRESS", "REJECT", true, false)
}

func (a *API) ApproveSite(c *gin.Context) {
	u := auth.MustUser(c)
	if !auth.IsAdmin(u.Role) {
		c.JSON(http.StatusForbidden, gin.H{"error": "only owner can approve"})
		return
	}
	siteID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	key := c.GetHeader("Idempotency-Key")
	if key == "" {
		key = c.GetHeader("X-Idempotency-Key")
	}
	var batchID uuid.UUID
	var pool int64
	err = a.db(c).Transaction(func(tx *gorm.DB) error {
		var site models.Site
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&site, "id = ?", siteID).Error; err != nil {
			return errf("site not found")
		}
		if site.Status == "APPROVED" {
			return nil
		}
		if site.Status != "COMPLETED" {
			return errf("site must be COMPLETED before approval")
		}
		if site.CompletionDate == nil {
			return errf("completion Date is required before approval")
		}
		var asg models.Assignment
		if err := tx.Where("site_id = ? AND status = ?", siteID, "ACTIVE").First(&asg).Error; err != nil {
			return errf("no active assignment")
		}
		if key != "" {
			var existing models.Approval
			if err := tx.Where("idempotency_key = ?", key).First(&existing).Error; err == nil {
				batchID = existing.ID
				return nil
			}
		}
		var n int64
		tx.Model(&models.Approval{}).Where("assignment_id = ?", asg.ID).Count(&n)
		if n > 0 {
			return errf("already approved")
		}
		appr := models.Approval{AssignmentID: asg.ID, ApprovedBy: u.ID, IdempotencyKey: strPtr(key)}
		if err := tx.Create(&appr).Error; err != nil {
			return err
		}
		batch := models.EarningBatch{AssignmentID: asg.ID, SiteID: siteID, SitePoolPaise: asg.SitePoolPaise}
		if err := tx.Create(&batch).Error; err != nil {
			return err
		}
		batchID = batch.ID
		pool = asg.SitePoolPaise
		var workers []models.AssignmentWorker
		if err := tx.Where("assignment_id = ?", asg.ID).Find(&workers).Error; err != nil {
			return err
		}
		var sum int64
		now := time.Now()
		for _, w := range workers {
			sum += w.EarningPaise
			if err := tx.Create(&models.EarningLine{
				BatchID: batch.ID, EmployeeID: w.EmployeeID, Role: w.Role, AmountPaise: w.EarningPaise,
			}).Error; err != nil {
				return err
			}
			if err := tx.Create(&models.LedgerEntry{
				EmployeeID: w.EmployeeID, EntryType: "EARNING", AmountPaise: w.EarningPaise,
				Description: "Approved site earning", SiteID: &siteID, AssignmentID: &asg.ID, OccurredAt: now,
			}).Error; err != nil {
				return err
			}
		}
		if sum != pool {
			return errf("earning lines do not sum to site pool")
		}
		if err := tx.Model(&asg).Update("status", "APPROVED").Error; err != nil {
			return err
		}
		return transition(tx, &site, "APPROVED", "approved")
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "batchId": batchID, "postedPaise": pool})
}

func (a *API) fieldTransition(c *gin.Context, from, to, event string, reasonRequired, installerOnly bool) {
	u := auth.MustUser(c)
	siteID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body struct {
		Reason         string `json:"reason"`
		Notes          string `json:"notes"`
		CompletionDate string `json:"completionDate"`
		ClientOpID     string `json:"clientOpId"`
	}
	_ = c.ShouldBindJSON(&body)
	if r, ok := c.Get("rejectReason"); ok {
		body.Reason, _ = r.(string)
	}
	if reasonRequired && strings.TrimSpace(body.Reason) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reason required"})
		return
	}
	err = a.db(c).Transaction(func(tx *gorm.DB) error {
		var site models.Site
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&site, "id = ?", siteID).Error; err != nil {
			return errf("site not found")
		}
		if site.Status != from {
			return errf("site is " + site.Status + ", expected " + from)
		}
		var asg models.Assignment
		if err := tx.Where("site_id = ? AND status = ?", siteID, "ACTIVE").First(&asg).Error; err != nil {
			return errf("no active assignment")
		}
		if u.Role == "installer" || u.Role == "helper" {
			if u.EmployeeID == nil {
				return errf("no employee profile")
			}
			var w models.AssignmentWorker
			if err := tx.Where("assignment_id = ? AND employee_id = ?", asg.ID, *u.EmployeeID).First(&w).Error; err != nil {
				return errf("not assigned to this site")
			}
			if installerOnly && w.Role != "INSTALLER" {
				return errf("only the lead installer can start or complete")
			}
		} else if !auth.IsAdmin(u.Role) && u.Role != "coordinator" {
			return errf("forbidden")
		}
		if event == "COMPLETE" {
			if d := parseDate(body.CompletionDate); d != nil {
				site.CompletionDate = d
			}
			if site.CompletionDate == nil {
				return errf("completion Date is required to complete")
			}
		}
		if body.ClientOpID != "" {
			var existing models.InstallationEvent
			if err := tx.Where("client_op_id = ?", body.ClientOpID).First(&existing).Error; err == nil {
				return nil
			}
		}
		note := body.Notes
		if body.Reason != "" {
			note = body.Reason
		}
		ev := models.InstallationEvent{
			SiteID: siteID, AssignmentID: asg.ID, EventType: event, Notes: strPtr(note), ClientOpID: strPtr(body.ClientOpID),
		}
		if err := tx.Create(&ev).Error; err != nil {
			return err
		}
		return transition(tx, &site, to, note)
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "status": to})
}

func (a *API) MySites(c *gin.Context) {
	u := auth.MustUser(c)
	if u.EmployeeID == nil {
		c.JSON(http.StatusOK, gin.H{"sites": []any{}})
		return
	}
	var workers []models.AssignmentWorker
	if err := a.db(c).
		Joins("JOIN assignments ON assignments.id = assignment_workers.assignment_id").
		Joins("JOIN sites ON sites.id = assignments.site_id").
		Where("assignment_workers.employee_id = ? AND assignments.status IN ? AND sites.status <> ?",
			*u.EmployeeID, []string{"ACTIVE", "APPROVED"}, "APPROVED").
		Preload("Employee").
		Find(&workers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	list := []gin.H{}
	byAssignment := make(map[uuid.UUID]gin.H)
	for _, w := range workers {
		if item, ok := byAssignment[w.AssignmentID]; ok {
			roles := item["myRoles"].([]string)
			roles = append(roles, w.Role)
			item["myRoles"] = roles
			item["myRole"] = strings.Join(roles, ", ")
			item["estimatedEarningPaise"] = item["estimatedEarningPaise"].(int64) + w.EarningPaise
			continue
		}
		var asg models.Assignment
		if err := a.db(c).First(&asg, "id = ?", w.AssignmentID).Error; err != nil {
			continue
		}
		var site models.Site
		if err := a.db(c).First(&site, "id = ?", asg.SiteID).Error; err != nil {
			continue
		}
		item := siteJSON(site)
		item["myRole"] = w.Role
		item["myRoles"] = []string{w.Role}
		item["estimatedEarningPaise"] = w.EarningPaise
		item["sitePoolPaise"] = asg.SitePoolPaise
		item["helperSharePaise"] = asg.HelperSharePaise
		item["installerEarningPaise"] = asg.InstallerEarningPaise
		item["assignmentId"] = asg.ID
		item["estimated"] = true
		byAssignment[w.AssignmentID] = item
		list = append(list, item)
	}
	c.JSON(http.StatusOK, gin.H{"sites": list})
}

func transition(tx *gorm.DB, site *models.Site, to, reason string) error {
	from := site.Status
	site.Status = to
	if err := tx.Save(site).Error; err != nil {
		return err
	}
	h := models.SiteStatusHistory{SiteID: site.ID, FromStatus: strPtr(from), ToStatus: to, Reason: strPtr(reason)}
	return tx.Create(&h).Error
}

func uniqueUUIDs(in []string) []uuid.UUID {
	seen := map[uuid.UUID]struct{}{}
	var out []uuid.UUID
	for _, s := range in {
		id, err := uuid.Parse(strings.TrimSpace(s))
		if err != nil {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func parseUUIDList(in []string) ([]uuid.UUID, error) {
	seen := make(map[uuid.UUID]struct{}, len(in))
	out := make([]uuid.UUID, 0, len(in))
	for _, raw := range in {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			return nil, err
		}
		if _, exists := seen[id]; exists {
			return nil, errf("duplicate employee in the same role")
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}

func splitEarning(total int64, count int) []int64 {
	if count < 1 {
		return nil
	}
	shares := make([]int64, count)
	base, remainder := total/int64(count), total%int64(count)
	for i := range shares {
		shares[i] = base
		if int64(i) < remainder {
			shares[i]++
		}
	}
	return shares
}
