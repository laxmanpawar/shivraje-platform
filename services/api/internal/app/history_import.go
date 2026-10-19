package app

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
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

// HistoryResult counts what the installation workbook wrote.
type HistoryResult struct {
	EmployeesCreated   int `json:"employeesCreated"`
	EmployeesUpdated   int `json:"employeesUpdated"`
	SitesCreated       int `json:"sitesCreated"`
	SitesMatched       int `json:"sitesMatched"`
	Assignments        int `json:"assignments"`
	AssignmentsUpdated int `json:"assignmentsUpdated"`
	Payments           int `json:"payments"`
	Skipped            int `json:"skipped"`
}

type directoryEmployee struct {
	code, name, mobile, role string
}

var historySheets = []string{
	"Installations_1",
	"May_Installations",
	"June_Installations",
	"July_Installations",
	"August_Installations",
	"September_Installations",
	"Total_sites",
}

var historyPeople = []struct{ key, code, name string }{
	{"aniket", "ANIKET", "Aniket Chavan"},
	{"babu", "BABU", "Babu Solankar"},
	{"swapnil", "SWAPNIL", "Swapnil Shelar"},
	{"onkar", "ONKAR", "Onkar Shelvane"},
	{"rushi", "RUSHI", "Rushi Chorage"},
	{"nilesh", "NILESH", "Nilesh Solankar"},
	{"mauli", "MAULI", "Mauli Chavan"},
	{"pinu", "PINU", "Pinu Solankar"},
	{"prasad", "PRASAD", "Prasad Dombale"},
	{"ram", "RAM", "Ram P"},
	{"gaju", "GAJU", "Gaju Shelvane"},
	{"bandu", "BANDU", "Bandu Kakde"},
	{"ashru", "ASHRU", "Ashru Kakde"},
	{"rohan", "ROHAN", "Rohan Bhore"},
	{"mithu", "MITHU", "Mithu Shelvane"},
	{"diga", "DIGA", "Diga Shelvane"},
	{"ganesh", "GANESH", "Ganesh Chavan"},
	{"datta", "DATTA", "Datta Lohar"},
	{"pravin", "PRAVIN", "Pravin Chavan"},
	{"pappu", "PAPPU", "Pappu S"},
	{"vishal-m", "VISHALM", "Vishal M Shelvane"},
	{"vishal-v", "VISHALV", "Vishal V Shelvane"},
	{"suraj", "SURAJ", "Suraj Solankar"},
	{"haus", "HAUS", "Haus Patil"},
}

var historyHeaderKey = map[string]string{
	"aniket": "aniket", "babu": "babu", "swapnil": "swapnil", "onkar": "onkar",
	"rushi c": "rushi", "rushi": "rushi", "nilesh": "nilesh", "mauli c": "mauli", "mauli": "mauli",
	"pinu": "pinu", "prasad": "prasad", "ram p": "ram", "gaju": "gaju", "gaju shelvane": "gaju",
	"bandu k": "bandu", "ashru k": "ashru", "rohan b": "rohan", "mithu s": "mithu", "mithu": "mithu",
	"diga s": "diga", "ganesh c": "ganesh", "datta lohar": "datta", "pravin c": "pravin",
	"pappu s": "pappu", "vishal ms": "vishal-m", "vishal vs": "vishal-v", "suraj s": "suraj",
	"aniket chavan": "aniket", "babu solankar": "babu", "swapnil shelar": "swapnil",
	"onkar shelvane": "onkar", "rushi chavan": "rushi", "nilesh solankar": "nilesh",
	"pinu solankar": "pinu", "prasad dombale": "prasad", "ram pawar": "ram",
	"pravin chavan": "pravin", "pappu shelvane": "pappu", "ashru kakde": "ashru",
	"bandu kakde": "bandu", "rohan bhore": "rohan", "suraj solankar": "suraj",
	"vishal manik shelvane": "vishal-m", "vishal vaman shelvane": "vishal-v",
	"mauli chavan": "mauli", "mithu shelvane": "mithu", "diga shelvane": "diga",
	"ganesh chavan": "ganesh",
	"delta":         "",
}

var historyPayKey = map[string]string{
	"aniket chavan": "aniket", "ashru kakde": "ashru", "babu solankar": "babu",
	"bandu kakde": "bandu", "gaju shelvane": "gaju", "mauli chavan": "mauli",
	"mithu shelvane": "mithu", "nilesh solankar": "nilesh", "onkar shelvane": "onkar",
	"pinu solankar": "pinu", "prasad dombale": "prasad", "pravin chavan": "pravin",
	"rushi chorage": "rushi", "suraj solankar": "suraj", "swapnil shelar": "swapnil",
	"vishal m shelvane": "vishal-m", "vishal v shelvane": "vishal-v", "rohan bhore": "rohan",
	"datta lohar": "datta", "haus patil": "haus", "diga shelvane": "diga", "ganesh chavan": "ganesh",
}

var addrPattern = regexp.MustCompile(`(?i)vill(?:age)?\s*[-:]?\s*(.*?)\s*taluka\s*[-:]?\s*(.*?)\s*dist(?:rict)?\s*[-:]?\s*(.*)`)
var codePattern = regexp.MustCompile(`[^A-Z0-9]`)

type histShare struct {
	employeeID uuid.UUID
	paise      int64
}

type historySiteDetails struct {
	beneficiaryID string
	siteID        string
	projectNo     string
	name          string
	contactNo     string
	pump          string
	address       string
	city          string
	tehsil        string
	village       string
	when          *time.Time
}

// ImportHistoryWorkbook imports the uploaded installation workbook.
func (a *API) ImportHistoryWorkbook(c *gin.Context) {
	file, hdr, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "history workbook required"})
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !strings.EqualFold(filepath.Ext(hdr.Filename), ".xlsx") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "upload an .xlsx workbook"})
		return
	}

	tmp, err := os.CreateTemp("", "history-*.xlsx")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if _, err := tmp.Write(data); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	res, err := ImportHistory(a.db(c), tmp.Name())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

// ImportHistory loads employees and installation history; the Payments sheet is optional.
// A blank payment note is stored as "Payment".
func ImportHistory(db *gorm.DB, path string) (HistoryResult, error) {
	var res HistoryResult
	f, err := excelize.OpenFile(path)
	if err != nil {
		return res, err
	}
	defer f.Close()

	directory, err := loadHistoryDirectory(f)
	if err != nil {
		return res, err
	}

	var owner models.User
	if err := db.Where("role = ?", "owner").First(&owner).Error; err != nil {
		return res, fmt.Errorf("owner user required: %w", err)
	}
	var version models.RateTemplateVersion
	if err := db.Where("is_current = ?", true).First(&version).Error; err != nil {
		return res, fmt.Errorf("rate template required: %w", err)
	}
	hash, err := auth.HashPassword("ChangeMe@123")
	if err != nil {
		return res, err
	}
	catalog := map[string]struct{ code, name string }{}
	for _, p := range historyPeople {
		catalog[p.key] = struct{ code, name string }{p.code, p.name}
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		for _, row := range directory {
			if err := upsertDirectoryEmployee(tx, hash, row, &res); err != nil {
				return err
			}
		}

		byKey := map[string]models.Employee{}
		nextMobile := 8100000001
		var ensure func(key, code, name string) (models.Employee, error)
		ensure = func(key, code, name string) (models.Employee, error) {
			if emp, ok := byKey[key]; ok {
				return emp, nil
			}
			var named models.Employee
			if err := tx.Where("LOWER(full_name) = ?", normName(name)).Limit(1).Find(&named).Error; err != nil {
				return named, err
			}
			if named.ID != uuid.Nil {
				byKey[key] = named
				return named, nil
			}
			var emp models.Employee
			if err := tx.Where("employee_code = ?", code).Limit(1).Find(&emp).Error; err != nil {
				return emp, err
			}
			if emp.ID != uuid.Nil {
				if normName(emp.FullName) == normName(name) {
					byKey[key] = emp
					return emp, nil
				}
				code = code + "2"
				emp = models.Employee{}
				if err := tx.Where("employee_code = ?", code).Limit(1).Find(&emp).Error; err != nil {
					return emp, err
				}
				if emp.ID != uuid.Nil && normName(emp.FullName) == normName(name) {
					byKey[key] = emp
					return emp, nil
				}
			}
			for {
				var n int64
				if err := tx.Model(&models.User{}).Where("mobile = ?", strconv.Itoa(nextMobile)).Count(&n).Error; err != nil {
					return emp, err
				}
				if n == 0 {
					break
				}
				nextMobile++
			}
			mobile := strconv.Itoa(nextMobile)
			nextMobile++
			emp = models.Employee{}
			user := models.User{
				EmployeeCode: code, Mobile: mobile, PasswordHash: hash,
				FullName: name, Role: "installer", IsActive: true,
			}
			if err := tx.Create(&user).Error; err != nil {
				return emp, err
			}
			emp = models.Employee{
				UserID: &user.ID, EmployeeCode: code, FullName: name,
				Mobile: mobile, WorkerRole: "installer", IsActive: true,
			}
			if err := tx.Create(&emp).Error; err != nil {
				return emp, err
			}
			byKey[key] = emp
			res.EmployeesCreated++
			return emp, nil
		}
		for _, p := range historyPeople {
			if _, err := ensure(p.key, p.code, p.name); err != nil {
				return err
			}
		}

		var existing []models.Site
		if err := tx.Find(&existing).Error; err != nil {
			return err
		}
		byBeneficiary := map[string]models.Site{}
		byName := map[string][]models.Site{}
		for _, s := range existing {
			byBeneficiary[s.BeneficiaryID] = s
			byName[normName(s.BeneficiaryName)] = append(byName[normName(s.BeneficiaryName)], s)
		}
		used := map[uuid.UUID]bool{}

		availableSheets := map[string]bool{}
		for _, sheet := range f.GetSheetList() {
			availableSheets[sheet] = true
		}
		for _, sheet := range historySheets {
			if !availableSheets[sheet] {
				continue
			}
			rows, err := f.GetRows(sheet)
			if err != nil {
				return err
			}
			if len(rows) == 0 {
				res.Skipped++
				continue
			}
			col := map[string]int{}
			for i, h := range rows[0] {
				col[normName(h)] = i
			}
			nameCol, okName := col["customer name"]
			if !okName {
				continue
			}
			for r := 1; r < len(rows); r++ {
				row := rows[r]
				name := cell(row, nameCol)
				if name == "" || isTotalName(name) {
					continue
				}
				if rate, ok := rupees(cell(row, firstCol(col, "rate", "price"))); ok && rate > 10000*100 {
					res.Skipped++
					continue
				}
				details := historySiteDetailsFromRow(sheet, col, row)

				var shares []histShare
				for i, header := range rows[0] {
					key, known := historyHeaderKey[normName(header)]
					if !known || key == "" {
						continue
					}
					paise, ok := rupees(cell(row, i))
					if !ok || paise <= 0 {
						continue
					}
					person := catalog[key]
					emp, err := ensure(key, person.code, person.name)
					if err != nil {
						return err
					}
					shares = addShare(shares, emp.ID, paise)
				}

				site, created, matched, err := placeHistorySite(tx, byBeneficiary, byName, used, details, len(shares) > 0)
				if err != nil {
					return err
				}
				if created {
					res.SitesCreated++
				}
				if matched {
					res.SitesMatched++
				}
				used[site.ID] = true
				rememberSite(byBeneficiary, byName, site)
				if len(shares) == 0 {
					continue
				}
				createdAsg, updatedAsg, err := applyHistoryWages(tx, &site, version.ID, owner.ID, shares, details.when)
				if err != nil {
					return err
				}
				rememberSite(byBeneficiary, byName, site)
				if createdAsg {
					res.Assignments++
				}
				if updatedAsg {
					res.AssignmentsUpdated++
				}
			}
		}

		if historyHasSheet(f, "Payments") {
			payRows, err := f.GetRows("Payments")
			if err != nil {
				return err
			}
			for i := 1; i < len(payRows); i++ {
				row := payRows[i]
				name := cell(row, 0)
				if name == "" || isTotalName(name) {
					continue
				}
				paise, ok := rupees(cell(row, 1))
				if !ok || paise <= 0 {
					continue
				}
				key := historyPayKey[normName(name)]
				code, full := codeFromName(name), strings.TrimSpace(name)
				if key != "" {
					code, full = catalog[key].code, catalog[key].name
				} else {
					key = normName(name)
				}
				emp, err := ensure(key, code, full)
				if err != nil {
					return err
				}
				desc := strings.TrimSpace(cell(row, 2))
				if desc == "" {
					desc = "Payment"
				}
				idem := fmt.Sprintf("hist-pay-%d", i+1)
				var n int64
				if err := tx.Model(&models.Payment{}).Where("idempotency_key = ?", idem).Count(&n).Error; err != nil {
					return err
				}
				if n > 0 {
					continue
				}
				occurred := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
				if t := parseHistoryDate(cell(row, 3)); t != nil {
					occurred = *t
				}
				pay := models.Payment{
					EmployeeID: emp.ID, AmountPaise: paise, Method: paymentMethod(desc),
					Description: desc, IdempotencyKey: &idem, OccurredAt: occurred,
				}
				if err := tx.Create(&pay).Error; err != nil {
					return err
				}
				if err := tx.Create(&models.LedgerEntry{
					EmployeeID: emp.ID, EntryType: "PAYMENT", AmountPaise: -paise,
					Description: desc, PaymentID: &pay.ID, OccurredAt: occurred,
				}).Error; err != nil {
					return err
				}
				res.Payments++
			}
		}
		return nil
	})
	return res, err
}

func historySiteDetailsFromRow(sheet string, col map[string]int, row []string) historySiteDetails {
	name := cell(row, colIndex(col, "customer name"))
	addr := cell(row, colIndex(col, "address"))
	rawDate := cell(row, firstCol(col, "date", "completion date"))
	pump := platform.CanonicalCapacity(cell(row, firstCol(col, "pump load", "pump capacity", "pump")))
	village, taluka, dist := splitAddress(addr)
	city := cell(row, colIndex(col, "city"))
	if city == "" {
		city = dist
	}
	tehsil := cell(row, colIndex(col, "tehsil"))
	if tehsil == "" {
		tehsil = taluka
	}
	bid := cell(row, firstCol(col, "beneficiary id", "beneficiary name", "beneficiary no"))
	siteID := bid
	if siteID == "" {
		siteID = historyBeneficiaryID(sheet, name, rawDate, pump, addr)
	}
	return historySiteDetails{
		beneficiaryID: bid,
		siteID:        siteID,
		projectNo:     cell(row, firstCol(col, "project", "project no", "project number", "projectno")),
		name:          name,
		contactNo:     cell(row, firstCol(col, "contact", "contact no", "contact number")),
		pump:          pump,
		address:       addr,
		city:          city,
		tehsil:        tehsil,
		village:       village,
		when:          parseHistoryDate(rawDate),
	}
}

func historyHasSheet(f *excelize.File, name string) bool {
	for _, sheet := range f.GetSheetList() {
		if sheet == name {
			return true
		}
	}
	return false
}

func placeHistorySite(tx *gorm.DB, byBeneficiary map[string]models.Site, byName map[string][]models.Site, used map[uuid.UUID]bool, details historySiteDetails, hasCrew bool) (models.Site, bool, bool, error) {
	if details.beneficiaryID != "" {
		if site, ok := byBeneficiary[details.beneficiaryID]; ok {
			if err := fillSite(tx, &site, details, true); err != nil {
				return site, false, false, err
			}
			return site, false, false, nil
		}
	}
	if site, ok := matchExistingSite(byName[normName(details.name)], used, details.pump, details.village); ok {
		if err := fillSite(tx, &site, details, hasCrew); err != nil {
			return site, false, false, err
		}
		return site, false, true, nil
	}
	site := models.Site{
		ProjectNo:     strPtr(details.projectNo),
		BeneficiaryID: details.siteID, BeneficiaryName: strings.TrimSpace(details.name),
		ContactNo: strPtr(details.contactNo), Address: strPtr(details.address),
		City: strPtr(details.city), Tehsil: strPtr(details.tehsil),
		CompletionDate: details.when, PumpCapacity: details.pump, Status: historyStatus(hasCrew, details.when),
	}
	if err := tx.Create(&site).Error; err != nil {
		return site, false, false, err
	}
	if err := tx.Create(&models.SiteStatusHistory{
		SiteID: site.ID, ToStatus: site.Status, Reason: strPtr("historical import"),
	}).Error; err != nil {
		return site, false, false, err
	}
	return site, true, false, nil
}

func matchExistingSite(candidates []models.Site, used map[uuid.UUID]bool, pump, village string) (models.Site, bool) {
	var open []models.Site
	for _, s := range candidates {
		if used[s.ID] || !canAttachHistory(s.Status) {
			continue
		}
		if pump != "" && s.PumpCapacity != "" && s.PumpCapacity != pump {
			continue
		}
		open = append(open, s)
	}
	if len(open) == 1 {
		return open[0], true
	}
	if village != "" {
		var narrowed []models.Site
		v := normName(village)
		for _, s := range open {
			if s.Address != nil && strings.Contains(normName(*s.Address), v) {
				narrowed = append(narrowed, s)
			}
		}
		if len(narrowed) == 1 {
			return narrowed[0], true
		}
	}
	return models.Site{}, false
}

func canAttachHistory(status string) bool {
	switch status {
	case "UNASSIGNED", "COMPLETED", "CANCELLED", "ASSIGNED", "APPROVED":
		return true
	default:
		return false
	}
}

func fillSite(tx *gorm.DB, site *models.Site, details historySiteDetails, hasCrew bool) error {
	if details.beneficiaryID != "" && site.BeneficiaryID != details.beneficiaryID {
		site.BeneficiaryID = details.beneficiaryID
	}
	if (site.ProjectNo == nil || strings.TrimSpace(*site.ProjectNo) == "") && details.projectNo != "" {
		site.ProjectNo = strPtr(details.projectNo)
	}
	if (site.ContactNo == nil || strings.TrimSpace(*site.ContactNo) == "") && details.contactNo != "" {
		site.ContactNo = strPtr(details.contactNo)
	}
	if site.PumpCapacity == "" && details.pump != "" {
		site.PumpCapacity = details.pump
	}
	if (site.Address == nil || strings.TrimSpace(*site.Address) == "") && details.address != "" {
		site.Address = strPtr(details.address)
	}
	if (site.Tehsil == nil || strings.TrimSpace(*site.Tehsil) == "") && details.tehsil != "" {
		site.Tehsil = strPtr(details.tehsil)
	}
	if (site.City == nil || strings.TrimSpace(*site.City) == "") && details.city != "" {
		site.City = strPtr(details.city)
	}
	if site.CompletionDate == nil {
		site.CompletionDate = details.when
	}
	if !hasCrew && site.Status == "UNASSIGNED" && site.CompletionDate != nil {
		return markHistoryCompleted(tx, site)
	}
	return tx.Save(site).Error
}

func markHistoryCompleted(tx *gorm.DB, site *models.Site) error {
	if site.Status != "UNASSIGNED" {
		return nil
	}
	return transition(tx, site, "COMPLETED", "historical import")
}

func loadHistoryDirectory(f *excelize.File) ([]directoryEmployee, error) {
	for _, name := range []string{"Employees", "employees", "Employee Directory"} {
		rows, err := f.GetRows(name)
		if err != nil || len(rows) <= 1 {
			continue
		}
		return buildEmployeeRows(rows)
	}
	return nil, nil
}

func buildEmployeeRows(rows [][]string) ([]directoryEmployee, error) {
	var out []directoryEmployee
	for i, row := range rows {
		if i == 0 {
			continue
		}
		name := strings.TrimSpace(cell(row, 1))
		code := strings.TrimSpace(cell(row, 0))
		if name == "" || code == "" {
			continue
		}
		out = append(out, directoryEmployee{
			code: code, name: name,
			mobile: strings.TrimSpace(cell(row, 2)),
			role:   strings.TrimSpace(cell(row, 3)),
		})
	}
	return out, nil
}

func sheetRoles(role string) (userRole, workerRole string) {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "admin":
		return "owner", "office"
	case "installer":
		return "installer", "installer"
	default:
		return "helper", "helper"
	}
}

func claimMobile(tx *gorm.DB, want string, userID uuid.UUID, fallback string) (string, error) {
	free := func(candidate string) (bool, error) {
		q := tx.Model(&models.User{}).Where("mobile = ?", candidate)
		if userID != uuid.Nil {
			q = q.Where("id <> ?", userID)
		}
		var n int64
		if err := q.Count(&n).Error; err != nil {
			return false, err
		}
		return n == 0, nil
	}
	want = strings.TrimSpace(want)
	if want != "" {
		ok, err := free(want)
		if err != nil {
			return "", err
		}
		if ok {
			return want, nil
		}
	}
	candidate := fallback
	for i := 0; i < 20; i++ {
		if i > 0 {
			candidate = fmt.Sprintf("%s-%d", fallback, i)
		}
		ok, err := free(candidate)
		if err != nil {
			return "", err
		}
		if ok {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("no free mobile for %s", fallback)
}

func upsertDirectoryEmployee(tx *gorm.DB, hash string, row directoryEmployee, res *HistoryResult) error {
	userRole, workerRole := sheetRoles(row.role)
	var emp models.Employee
	if err := tx.Where("LOWER(full_name) = ?", normName(row.name)).Limit(1).Find(&emp).Error; err != nil {
		return err
	}
	if emp.ID == uuid.Nil {
		if err := tx.Where("employee_code = ?", row.code).Limit(1).Find(&emp).Error; err != nil {
			return err
		}
	}
	if emp.ID == uuid.Nil {
		mobile, err := claimMobile(tx, row.mobile, uuid.Nil, row.code)
		if err != nil {
			return err
		}
		user := models.User{
			EmployeeCode: row.code, Mobile: mobile, PasswordHash: hash,
			FullName: row.name, Role: userRole, IsActive: true,
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		shown := row.mobile
		if shown == "" {
			shown = mobile
		}
		emp = models.Employee{
			UserID: &user.ID, EmployeeCode: row.code, FullName: row.name,
			Mobile: shown, WorkerRole: workerRole, IsActive: true,
		}
		if err := tx.Create(&emp).Error; err != nil {
			return err
		}
		res.EmployeesCreated++
		return nil
	}
	var taken models.Employee
	if err := tx.Where("employee_code = ? AND id <> ?", row.code, emp.ID).Limit(1).Find(&taken).Error; err != nil {
		return err
	}
	if taken.ID == uuid.Nil {
		emp.EmployeeCode = row.code
	}
	emp.FullName = row.name
	if row.mobile != "" {
		emp.Mobile = row.mobile
	}
	emp.WorkerRole = workerRole
	emp.IsActive = true
	if err := tx.Save(&emp).Error; err != nil {
		return err
	}
	if emp.UserID != nil {
		var user models.User
		if err := tx.First(&user, "id = ?", *emp.UserID).Error; err != nil {
			return err
		}
		user.FullName = row.name
		user.Role = userRole
		user.EmployeeCode = emp.EmployeeCode
		user.IsActive = true
		mobile, err := claimMobile(tx, row.mobile, user.ID, emp.EmployeeCode)
		if err != nil {
			return err
		}
		user.Mobile = mobile
		if err := tx.Save(&user).Error; err != nil {
			return err
		}
	}
	res.EmployeesUpdated++
	return nil
}

func applyHistoryWages(tx *gorm.DB, site *models.Site, versionID, ownerID uuid.UUID, shares []histShare, when *time.Time) (bool, bool, error) {
	var asg models.Assignment
	if err := tx.Where("site_id = ?", site.ID).Order("version DESC").Limit(1).Find(&asg).Error; err != nil {
		return false, false, err
	}
	if asg.ID == uuid.Nil {
		if err := writeHistoryAssignment(tx, site, versionID, ownerID, shares, when); err != nil {
			return false, false, err
		}
		return true, false, nil
	}
	var historical int64
	if err := tx.Model(&models.LedgerEntry{}).
		Where("assignment_id = ? AND entry_type = ? AND description = ?", asg.ID, "EARNING", "Historical installation earning").
		Count(&historical).Error; err != nil {
		return false, false, err
	}
	if historical == 0 {
		return false, false, nil
	}
	if err := replaceHistoryWages(tx, &asg, site, shares, when); err != nil {
		return false, false, err
	}
	return false, true, nil
}

func replaceHistoryWages(tx *gorm.DB, asg *models.Assignment, site *models.Site, shares []histShare, when *time.Time) error {
	sort.SliceStable(shares, func(i, j int) bool { return shares[i].paise > shares[j].paise })
	var pool int64
	for _, s := range shares {
		pool += s.paise
	}
	occurred := time.Now().UTC()
	if when != nil {
		occurred = *when
	} else if site.CompletionDate != nil {
		occurred = *site.CompletionDate
	}
	if err := tx.Where("assignment_id = ? AND entry_type = ?", asg.ID, "EARNING").Delete(&models.LedgerEntry{}).Error; err != nil {
		return err
	}
	var batches []models.EarningBatch
	if err := tx.Where("assignment_id = ?", asg.ID).Find(&batches).Error; err != nil {
		return err
	}
	for _, batch := range batches {
		if err := tx.Where("batch_id = ?", batch.ID).Delete(&models.EarningLine{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&batch).Error; err != nil {
			return err
		}
	}
	if err := tx.Where("assignment_id = ?", asg.ID).Delete(&models.AssignmentWorker{}).Error; err != nil {
		return err
	}
	asg.Capacity = site.PumpCapacity
	asg.SitePoolPaise = pool
	asg.HelperSharePaise = 0
	asg.InstallerEarningPaise = shares[0].paise
	asg.HelperCount = len(shares) - 1
	asg.Status = "APPROVED"
	if err := tx.Save(asg).Error; err != nil {
		return err
	}
	for i, s := range shares {
		role := "HELPER"
		if i == 0 {
			role = "INSTALLER"
		}
		if err := tx.Create(&models.AssignmentWorker{
			AssignmentID: asg.ID, EmployeeID: s.employeeID, Role: role, EarningPaise: s.paise,
		}).Error; err != nil {
			return err
		}
	}
	batch := models.EarningBatch{AssignmentID: asg.ID, SiteID: site.ID, SitePoolPaise: pool}
	if err := tx.Create(&batch).Error; err != nil {
		return err
	}
	for i, s := range shares {
		role := "HELPER"
		if i == 0 {
			role = "INSTALLER"
		}
		if err := tx.Create(&models.EarningLine{
			BatchID: batch.ID, EmployeeID: s.employeeID, Role: role, AmountPaise: s.paise,
		}).Error; err != nil {
			return err
		}
		if err := tx.Create(&models.LedgerEntry{
			EmployeeID: s.employeeID, EntryType: "EARNING", AmountPaise: s.paise,
			Description: "Historical installation earning", SiteID: &site.ID, AssignmentID: &asg.ID,
			OccurredAt: occurred,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

func writeHistoryAssignment(tx *gorm.DB, site *models.Site, versionID, ownerID uuid.UUID, shares []histShare, when *time.Time) error {
	sort.SliceStable(shares, func(i, j int) bool { return shares[i].paise > shares[j].paise })
	var pool int64
	for _, s := range shares {
		pool += s.paise
	}
	occurred := time.Now().UTC()
	if when != nil {
		occurred = *when
	} else if site.CompletionDate != nil {
		occurred = *site.CompletionDate
	}
	asg := models.Assignment{
		SiteID: site.ID, Version: 1, Status: "APPROVED", RateTemplateVersionID: versionID,
		Capacity: site.PumpCapacity, SitePoolPaise: pool, HelperSharePaise: 0,
		InstallerEarningPaise: shares[0].paise, HelperCount: len(shares) - 1,
	}
	if err := tx.Create(&asg).Error; err != nil {
		return err
	}
	for i, s := range shares {
		role := "HELPER"
		if i == 0 {
			role = "INSTALLER"
		}
		if err := tx.Create(&models.AssignmentWorker{
			AssignmentID: asg.ID, EmployeeID: s.employeeID, Role: role, EarningPaise: s.paise,
		}).Error; err != nil {
			return err
		}
	}
	if err := tx.Create(&models.Approval{AssignmentID: asg.ID, ApprovedBy: ownerID}).Error; err != nil {
		return err
	}
	batch := models.EarningBatch{AssignmentID: asg.ID, SiteID: site.ID, SitePoolPaise: pool}
	if err := tx.Create(&batch).Error; err != nil {
		return err
	}
	for i, s := range shares {
		role := "HELPER"
		if i == 0 {
			role = "INSTALLER"
		}
		if err := tx.Create(&models.EarningLine{
			BatchID: batch.ID, EmployeeID: s.employeeID, Role: role, AmountPaise: s.paise,
		}).Error; err != nil {
			return err
		}
		if err := tx.Create(&models.LedgerEntry{
			EmployeeID: s.employeeID, EntryType: "EARNING", AmountPaise: s.paise,
			Description: "Historical installation earning", SiteID: &site.ID, AssignmentID: &asg.ID,
			OccurredAt: occurred,
		}).Error; err != nil {
			return err
		}
	}
	if site.Status == "APPROVED" {
		return nil
	}
	return transition(tx, site, "APPROVED", "historical import")
}

func historyStatus(hasCrew bool, when *time.Time) string {
	if hasCrew {
		return "UNASSIGNED"
	}
	if when != nil {
		return "COMPLETED"
	}
	return "UNASSIGNED"
}

func rememberSite(byBeneficiary map[string]models.Site, byName map[string][]models.Site, site models.Site) {
	byBeneficiary[site.BeneficiaryID] = site
	key := normName(site.BeneficiaryName)
	list := byName[key]
	for i := range list {
		if list[i].ID == site.ID {
			list[i] = site
			byName[key] = list
			return
		}
	}
	byName[key] = append(list, site)
}

func addShare(shares []histShare, id uuid.UUID, paise int64) []histShare {
	for i := range shares {
		if shares[i].employeeID == id {
			shares[i].paise += paise
			return shares
		}
	}
	return append(shares, histShare{employeeID: id, paise: paise})
}

func historyBeneficiaryID(sheet, name, date, pump, addr string) string {
	sum := sha1.Sum([]byte(strings.Join([]string{sheet, normName(name), date, pump, normName(addr)}, "|")))
	return "HIST-" + strings.ToUpper(hex.EncodeToString(sum[:8]))
}

func splitAddress(addr string) (village, taluka, dist string) {
	m := addrPattern.FindStringSubmatch(addr)
	if m == nil {
		return "", "", ""
	}
	return cleanPlace(m[1]), cleanPlace(m[2]), cleanPlace(m[3])
}

func cleanPlace(s string) string {
	s = strings.Trim(s, " -")
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

func parseHistoryDate(s string) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	for _, layout := range []string{"2006-01-02", "02-01-2006", "2-1-2006", "02-01-06", "2-1-06", "02/01/2006", "2/1/2006", "02/01/06"} {
		if t, err := time.Parse(layout, s); err == nil {
			t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
			return &t
		}
	}
	if n, err := strconv.Atoi(strings.Split(s, ".")[0]); err == nil && n > 20000 && n < 80000 {
		t := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n)
		return &t
	}
	return nil
}

func rupees(s string) (int64, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", ""))
	if s == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return int64(math.Round(f * 100)), true
}

func paymentMethod(desc string) string {
	d := strings.ToLower(desc)
	if strings.Contains(d, "phonepay") || strings.Contains(d, "phone pay") || strings.Contains(d, "online") || strings.Contains(d, " pp") || strings.HasSuffix(d, "pp") {
		return "UPI"
	}
	return "CASH"
}

func isTotalName(name string) bool {
	n := normName(name)
	return n == "total" || n == "grand total" || strings.HasPrefix(n, "total ")
}

func normName(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

func codeFromName(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return "HISTEMP"
	}
	code := codePattern.ReplaceAllString(strings.ToUpper(parts[0]), "")
	if code == "" {
		return "HISTEMP"
	}
	if len(code) > 16 {
		code = code[:16]
	}
	return code
}

func cell(row []string, i int) string {
	if i < 0 || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}

func colIndex(col map[string]int, name string) int {
	if i, ok := col[name]; ok {
		return i
	}
	return -1
}

func firstCol(col map[string]int, names ...string) int {
	for _, name := range names {
		if i, ok := col[name]; ok {
			return i
		}
	}
	return -1
}
