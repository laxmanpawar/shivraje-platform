package app

import (
	"bytes"
	"encoding/csv"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shivraje/platform/api/internal/auth"
	"github.com/shivraje/platform/api/internal/models"
	"github.com/shivraje/platform/api/internal/platform"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

var siteSorts = map[string]string{
	"projectNo":       "project_no",
	"beneficiaryName": "beneficiary_name",
	"beneficiaryId":   "beneficiary_id",
	"address":         "address",
	"completionDate":  "completion_date",
	"pumpCapacity":    "pump_capacity",
	"status":          "status",
	"createdAt":       "created_at",
}

var siteSearchCols = []string{"project_no", "beneficiary_id", "beneficiary_name", "address", "tehsil", "pump_capacity", "status"}

func (a *API) ListSites(c *gin.Context) {
	page := readPage(c, siteSorts, "createdAt", true)
	status := strings.ToUpper(strings.TrimSpace(c.Query("status")))
	startDate, endDate, err := siteDateBounds(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	filtered := a.sitesQuery(c, page, status, startDate, endDate, true)
	total, err := countRows(filtered)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	totalAll, err := countRows(a.sitesQuery(c, page, status, startDate, endDate, false))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var sites []models.Site
	if err := filtered.Order(page.order()).Offset(page.offset()).Limit(page.PageSize).Find(&sites).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	out := []gin.H{}
	for _, s := range sites {
		out = append(out, siteJSON(s))
	}
	body := pageJSON(total, totalAll, page.Page, page.PageSize)
	body["sites"] = out
	c.JSON(http.StatusOK, body)
}

func siteDateBounds(c *gin.Context) (string, string, error) {
	startDate := strings.TrimSpace(c.Query("startDate"))
	endDate := strings.TrimSpace(c.Query("endDate"))
	for _, date := range []string{startDate, endDate} {
		if date == "" {
			continue
		}
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return "", "", errf("dates must use YYYY-MM-DD format")
		}
	}
	if startDate != "" && endDate != "" && startDate > endDate {
		return "", "", errf("startDate must be on or before endDate")
	}
	return startDate, endDate, nil
}

func (a *API) sitesQuery(c *gin.Context, page pageQuery, status, startDate, endDate string, withSearch bool) *gorm.DB {
	q := a.db(c).Model(&models.Site{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if startDate != "" {
		q = q.Where("completion_date >= ?", startDate)
	}
	if endDate != "" {
		end, _ := time.Parse("2006-01-02", endDate)
		q = q.Where("completion_date < ?", end.AddDate(0, 0, 1).Format("2006-01-02"))
	}
	if withSearch {
		q = applySearch(q, siteSearchCols, page.Q)
		q = applyColumnFilters(q, page.Columns)
	}
	return q
}

func (a *API) GetSite(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	u := auth.MustUser(c)
	if u.Role == "installer" || u.Role == "helper" {
		if u.EmployeeID == nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		var n int64
		a.db(c).Model(&models.AssignmentWorker{}).
			Joins("JOIN assignments ON assignments.id = assignment_workers.assignment_id").
			Where("assignments.site_id = ? AND assignment_workers.employee_id = ?", id, *u.EmployeeID).
			Count(&n)
		if n == 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": "not assigned to this site"})
			return
		}
	}
	var site models.Site
	if err := a.db(c).First(&site, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	var hist []models.SiteStatusHistory
	_ = a.db(c).Where("site_id = ?", id).Order("created_at").Find(&hist).Error
	history := []gin.H{}
	for _, h := range hist {
		history = append(history, gin.H{"from": h.FromStatus, "to": h.ToStatus, "reason": h.Reason, "at": h.CreatedAt, "createdBy": h.CreatedBy})
	}
	var asg models.Assignment
	workers := []gin.H{}
	if err := a.db(c).Where("site_id = ?", id).Order("version DESC").First(&asg).Error; err == nil {
		var rows []models.AssignmentWorker
		_ = a.db(c).Preload("Employee").Where("assignment_id = ?", asg.ID).Order("role DESC").Find(&rows).Error
		for _, w := range rows {
			workers = append(workers, gin.H{
				"employeeId": w.EmployeeID, "fullName": w.Employee.FullName, "employeeCode": w.Employee.EmployeeCode,
				"role": w.Role, "earningPaise": w.EarningPaise, "assignmentId": asg.ID, "assignmentVersion": asg.Version,
				"templateVersionId": asg.RateTemplateVersionID,
				"sitePoolPaise":     asg.SitePoolPaise, "helperSharePaise": asg.HelperSharePaise,
				"installerEarningPaise": asg.InstallerEarningPaise, "assignmentStatus": asg.Status,
			})
		}
	}
	c.JSON(http.StatusOK, gin.H{"site": siteJSON(site), "history": history, "team": workers})
}

func (a *API) CreateSite(c *gin.Context) {
	var body siteBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	id, err := a.upsertSite(c, body, true)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (a *API) UpdateSite(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body siteBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if err := a.updateSite(c, id, body); err != nil {
		status := http.StatusBadRequest
		if err.Error() == "not found" {
			status = http.StatusNotFound
		}
		if err.Error() == "beneficiary id already exists" {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id})
}

func (a *API) DeleteSite(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := a.deleteSite(c, id); err != nil {
		writeDeleteError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (a *API) DeleteSites(c *gin.Context) {
	ids, ok := bindIDs(c)
	if !ok {
		return
	}
	deleted, failures := 0, []gin.H{}
	for _, id := range ids {
		if err := a.deleteSite(c, id); err != nil {
			failures = append(failures, gin.H{"id": id, "error": err.Error()})
			continue
		}
		deleted++
	}
	c.JSON(http.StatusOK, gin.H{"deleted": deleted, "errors": failures})
}

var siteImportHeaders = []string{
	"ProjectNo", "BeneficiaryId", "BeneficiaryName", "ContactNo", "City", "Tehsil", "Address", "Date", "Aging", "PumpCapacity",
}

func (a *API) SiteImportTemplate(c *gin.Context) {
	f := excelize.NewFile()
	sheet := "Sites"
	_ = f.SetSheetName("Sheet1", sheet)
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"0B3D91"}, Pattern: 1},
	})
	example := []string{"3052", "MH25010001", "Example Beneficiary", "9876543210", "Dharashiv", "Dharashiv", "Near bus stand", "2026-04-01", "1", "7.5HP"}
	for i, h := range siteImportHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
		sample, _ := excelize.CoordinatesToCellName(i+1, 2)
		_ = f.SetCellValue(sheet, sample, example[i])
	}
	_ = f.SetCellStyle(sheet, "A1", "J1", style)
	_ = f.SetColWidth(sheet, "A", "J", 22)
	buf, err := f.WriteToBuffer()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Header("Content-Disposition", `attachment; filename="sites-import-template.xlsx"`)
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}

func (a *API) ImportSites(c *gin.Context) {
	file, hdr, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file required"})
		return
	}
	defer file.Close()
	rows, err := readImportRows(hdr.Filename, file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(rows) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "empty sheet"})
		return
	}
	idx := map[string]int{}
	for i, h := range rows[0] {
		idx[normalizeHeader(h)] = i
	}
	for _, n := range []string{"projectno", "beneficiaryid", "beneficiaryname", "contactno", "city", "tehsil", "address", "date", "aging", "pumpcapacity"} {
		if _, ok := idx[n]; !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing column " + n})
			return
		}
	}
	col := func(rec []string, k string) string {
		i := idx[k]
		if i >= len(rec) {
			return ""
		}
		return strings.TrimSpace(rec[i])
	}
	var upserts, errs int
	var errors []gin.H
	for _, rec := range rows[1:] {
		if rowBlank(rec) {
			continue
		}
		aging := 0
		if v := col(rec, "aging"); v != "" {
			aging, _ = strconv.Atoi(v)
		}
		body := siteBody{
			ProjectNo: col(rec, "projectno"), BeneficiaryID: col(rec, "beneficiaryid"),
			BeneficiaryName: col(rec, "beneficiaryname"), ContactNo: col(rec, "contactno"),
			City: col(rec, "city"), Tehsil: col(rec, "tehsil"), Address: col(rec, "address"),
			CompletionDate: col(rec, "date"), Aging: &aging, PumpCapacity: col(rec, "pumpcapacity"),
		}
		if _, err := a.upsertSite(c, body, false); err != nil {
			errs++
			errors = append(errors, gin.H{"beneficiaryId": body.BeneficiaryID, "error": err.Error()})
			continue
		}
		upserts++
	}
	_ = a.db(c).Create(&models.ImportBatch{
		Filename: &hdr.Filename, RowCount: upserts + errs, UpsertCount: upserts, ErrorCount: errs,
	}).Error
	c.JSON(http.StatusOK, gin.H{"upserted": upserts, "errors": errs, "errorRows": errors})
}

func normalizeHeader(h string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(h), " ", ""))
}

func rowBlank(rec []string) bool {
	for _, c := range rec {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func readImportRows(filename string, r io.Reader) ([][]string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".xlsx":
		raw, err := io.ReadAll(r)
		if err != nil {
			return nil, err
		}
		book, err := excelize.OpenReader(bytes.NewReader(raw))
		if err != nil {
			return nil, errf("could not read workbook")
		}
		defer book.Close()
		return book.GetRows(book.GetSheetName(0))
	case ".csv", "":
		cr := csv.NewReader(r)
		cr.TrimLeadingSpace = true
		return cr.ReadAll()
	default:
		return nil, errf("upload a .csv or .xlsx file")
	}
}

type siteBody struct {
	ProjectNo       string `json:"projectNo"`
	BeneficiaryID   string `json:"beneficiaryId"`
	BeneficiaryName string `json:"beneficiaryName"`
	ContactNo       string `json:"contactNo"`
	City            string `json:"city"`
	Tehsil          string `json:"tehsil"`
	Address         string `json:"address"`
	CompletionDate  string `json:"completionDate"`
	Aging           *int   `json:"aging"`
	PumpCapacity    string `json:"pumpCapacity"`
}

func (a *API) upsertSite(c *gin.Context, body siteBody, failIfEmpty bool) (uuid.UUID, error) {
	if strings.TrimSpace(body.BeneficiaryID) == "" {
		return uuid.Nil, errf("BeneficiaryId required")
	}
	if strings.TrimSpace(body.BeneficiaryName) == "" && failIfEmpty {
		return uuid.Nil, errf("BeneficiaryName required")
	}
	cap := platform.CanonicalCapacity(body.PumpCapacity)
	if cap == "" {
		return uuid.Nil, errf("pump capacity must be 3HP, 5HP, 7.5HP, or 10HP")
	}
	date := parseDate(body.CompletionDate)
	var existing models.Site
	err := a.db(c).Where("beneficiary_id = ?", body.BeneficiaryID).First(&existing).Error
	if err == gorm.ErrRecordNotFound {
		s := models.Site{
			ProjectNo: strPtr(body.ProjectNo), BeneficiaryID: body.BeneficiaryID, BeneficiaryName: body.BeneficiaryName,
			ContactNo: strPtr(body.ContactNo), City: strPtr(body.City), Tehsil: strPtr(body.Tehsil), Address: strPtr(body.Address),
			CompletionDate: date, Aging: body.Aging, PumpCapacity: cap, Status: "UNASSIGNED",
		}
		if err := a.db(c).Create(&s).Error; err != nil {
			return uuid.Nil, err
		}
		return s.ID, nil
	}
	if err != nil {
		return uuid.Nil, err
	}
	existing.ProjectNo = strPtr(body.ProjectNo)
	existing.BeneficiaryName = body.BeneficiaryName
	existing.ContactNo = strPtr(body.ContactNo)
	existing.City = strPtr(body.City)
	existing.Tehsil = strPtr(body.Tehsil)
	existing.Address = strPtr(body.Address)
	if date != nil {
		existing.CompletionDate = date
	}
	if body.Aging != nil {
		existing.Aging = body.Aging
	}
	existing.PumpCapacity = cap
	if err := a.db(c).Save(&existing).Error; err != nil {
		return uuid.Nil, err
	}
	return existing.ID, nil
}

func (a *API) updateSite(c *gin.Context, id uuid.UUID, body siteBody) error {
	if strings.TrimSpace(body.BeneficiaryID) == "" || strings.TrimSpace(body.BeneficiaryName) == "" {
		return errf("beneficiary id and name are required")
	}
	cap := platform.CanonicalCapacity(body.PumpCapacity)
	if cap == "" {
		return errf("pump capacity must be 3HP, 5HP, 7.5HP, or 10HP")
	}
	var site models.Site
	if err := a.db(c).First(&site, "id = ?", id).Error; err != nil {
		return errf("not found")
	}
	var other int64
	a.db(c).Model(&models.Site{}).Where("beneficiary_id = ? AND id <> ?", strings.TrimSpace(body.BeneficiaryID), id).Count(&other)
	if other > 0 {
		return errf("beneficiary id already exists")
	}
	site.ProjectNo = strPtr(body.ProjectNo)
	site.BeneficiaryID = strings.TrimSpace(body.BeneficiaryID)
	site.BeneficiaryName = strings.TrimSpace(body.BeneficiaryName)
	site.ContactNo = strPtr(body.ContactNo)
	site.City = strPtr(body.City)
	site.Tehsil = strPtr(body.Tehsil)
	site.Address = strPtr(body.Address)
	site.CompletionDate = parseDate(body.CompletionDate)
	site.Aging = body.Aging
	site.PumpCapacity = cap
	return a.db(c).Save(&site).Error
}

func (a *API) deleteSite(c *gin.Context, id uuid.UUID) error {
	var n int64
	if err := a.db(c).Model(&models.Assignment{}).Where("site_id = ?", id).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return errf("site has assignments and cannot be deleted")
	}
	return a.db(c).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("site_id = ?", id).Delete(&models.SiteStatusHistory{}).Error; err != nil {
			return err
		}
		res := tx.Delete(&models.Site{}, "id = ?", id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errf("not found")
		}
		return nil
	})
}
