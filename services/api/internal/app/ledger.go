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
)

var paymentSorts = map[string]string{
	"occurredAt":   "payments.occurred_at",
	"amountPaise":  "payments.amount_paise",
	"method":       "payments.method",
	"description":  "payments.description",
	"reference":    "payments.reference",
	"fullName":     "employees.full_name",
	"employeeCode": "employees.employee_code",
}

func (a *API) ListPayments(c *gin.Context) {
	page := readPage(c, paymentSorts, "occurredAt", true)
	filtered := a.paymentsQuery(c, page, true)
	total, err := countRows(filtered)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	totalAll, err := countRows(a.paymentsQuery(c, page, false))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var rows []struct {
		ID           uuid.UUID
		EmployeeID   uuid.UUID
		EmployeeCode string
		FullName     string
		AmountPaise  int64
		Method       string
		Reference    *string
		Description  string
		OccurredAt   time.Time
	}
	err = filtered.Select(`payments.id, payments.employee_id, employees.employee_code, employees.full_name,
		payments.amount_paise, payments.method, payments.reference, payments.description, payments.occurred_at`).
		Order(page.order()).Offset(page.offset()).Limit(page.PageSize).Scan(&rows).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	out := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		out = append(out, gin.H{
			"id": row.ID, "employeeId": row.EmployeeID, "employeeCode": row.EmployeeCode, "fullName": row.FullName,
			"amountPaise": row.AmountPaise, "method": row.Method, "reference": row.Reference,
			"description": row.Description, "occurredAt": row.OccurredAt,
		})
	}
	body := pageJSON(total, totalAll, page.Page, page.PageSize)
	body["payments"] = out
	c.JSON(http.StatusOK, body)
}

func (a *API) paymentsQuery(c *gin.Context, page pageQuery, withSearch bool) *gorm.DB {
	q := a.db(c).Model(&models.Payment{}).
		Joins("LEFT JOIN employees ON employees.id = payments.employee_id")
	if withSearch {
		q = applySearch(q, []string{
			"employees.full_name", "employees.employee_code", "payments.description",
			"payments.method", "payments.reference",
		}, page.Q)
		filters := map[string]string{}
		for col, value := range page.Columns {
			if col == "payments.amount_paise" {
				q = q.Where("CAST(payments.amount_paise / 100 AS TEXT) LIKE ? ESCAPE '\\'", likePattern(value))
				continue
			}
			filters[col] = value
		}
		q = applyColumnFilters(q, filters)
	}
	return q
}

func (a *API) CreatePayment(c *gin.Context) {
	u := auth.MustUser(c)
	if !auth.IsAdmin(u.Role) && u.Role != "accountant" {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	var body struct {
		EmployeeID  string `json:"employeeId"`
		AmountPaise int64  `json:"amountPaise"`
		Method      string `json:"method"`
		Reference   string `json:"reference"`
		Description string `json:"description"`
		OccurredAt  string `json:"occurredAt"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if strings.TrimSpace(body.Description) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "description is required"})
		return
	}
	if body.AmountPaise <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "amount must be positive"})
		return
	}
	method := strings.ToUpper(strings.TrimSpace(body.Method))
	switch method {
	case "CASH", "UPI", "BANK_TRANSFER", "CHEQUE", "OTHER":
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid method"})
		return
	}
	eid, err := uuid.Parse(body.EmployeeID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "employeeId required"})
		return
	}
	key := c.GetHeader("Idempotency-Key")
	occurred := time.Now()
	if body.OccurredAt != "" {
		if t, err := time.Parse(time.RFC3339, body.OccurredAt); err == nil {
			occurred = t
		} else if t, err := time.Parse("2006-01-02", body.OccurredAt); err == nil {
			occurred = t
		}
	}
	var pay models.Payment
	err = a.db(c).Transaction(func(tx *gorm.DB) error {
		if key != "" {
			var existing models.Payment
			if err := tx.Where("idempotency_key = ?", key).First(&existing).Error; err == nil {
				pay = existing
				return nil
			}
		}
		pay = models.Payment{
			EmployeeID: eid, AmountPaise: body.AmountPaise, Method: method,
			Reference: strPtr(body.Reference), Description: body.Description,
			IdempotencyKey: strPtr(key), OccurredAt: occurred,
		}
		if err := tx.Create(&pay).Error; err != nil {
			return err
		}
		return tx.Create(&models.LedgerEntry{
			EmployeeID: eid, EntryType: "PAYMENT", AmountPaise: -body.AmountPaise,
			Description: body.Description, PaymentID: &pay.ID, OccurredAt: occurred,
		}).Error
	})
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": pay.ID})
}

func (a *API) UpdatePayment(c *gin.Context) {
	u := auth.MustUser(c)
	if !auth.IsAdmin(u.Role) && u.Role != "accountant" {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body struct {
		EmployeeID  string `json:"employeeId"`
		AmountPaise int64  `json:"amountPaise"`
		Method      string `json:"method"`
		Reference   string `json:"reference"`
		Description string `json:"description"`
		OccurredAt  string `json:"occurredAt"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if strings.TrimSpace(body.Description) == "" || body.AmountPaise <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "description is required and amount must be positive"})
		return
	}
	method := strings.ToUpper(strings.TrimSpace(body.Method))
	switch method {
	case "CASH", "UPI", "BANK_TRANSFER", "CHEQUE", "OTHER":
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid method"})
		return
	}
	employeeID, err := uuid.Parse(body.EmployeeID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "employeeId required"})
		return
	}
	occurred, err := parsePaymentDate(body.OccurredAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid occurredAt"})
		return
	}
	err = a.db(c).Transaction(func(tx *gorm.DB) error {
		var payment models.Payment
		if err := tx.First(&payment, "id = ?", id).Error; err != nil {
			return errf("payment not found")
		}
		if strings.TrimSpace(body.OccurredAt) == "" {
			occurred = payment.OccurredAt
		}
		var employee models.Employee
		if err := tx.First(&employee, "id = ?", employeeID).Error; err != nil {
			return errf("employee not found")
		}
		var ledgerCount int64
		if err := tx.Model(&models.LedgerEntry{}).
			Where("payment_id = ? AND entry_type = ?", id, "PAYMENT").Count(&ledgerCount).Error; err != nil {
			return err
		}
		if ledgerCount != 1 {
			return errf("payment ledger entry is missing or inconsistent; cannot safely update payment")
		}
		var entry models.LedgerEntry
		if err := tx.Where("payment_id = ? AND entry_type = ?", id, "PAYMENT").First(&entry).Error; err != nil {
			return errf("payment ledger entry not found; cannot safely update payment")
		}
		payment.EmployeeID = employeeID
		payment.AmountPaise = body.AmountPaise
		payment.Method = method
		payment.Reference = strPtr(body.Reference)
		payment.Description = strings.TrimSpace(body.Description)
		payment.OccurredAt = occurred
		if err := tx.Save(&payment).Error; err != nil {
			return err
		}
		entry.EmployeeID = employeeID
		entry.AmountPaise = -body.AmountPaise
		entry.Description = payment.Description
		entry.OccurredAt = occurred
		return tx.Save(&entry).Error
	})
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id})
}

func (a *API) DeletePayment(c *gin.Context) {
	u := auth.MustUser(c)
	if !auth.IsAdmin(u.Role) && u.Role != "accountant" {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	err = a.db(c).Transaction(func(tx *gorm.DB) error {
		var payment models.Payment
		if err := tx.First(&payment, "id = ?", id).Error; err != nil {
			return errf("payment not found")
		}
		var ledgerCount int64
		if err := tx.Model(&models.LedgerEntry{}).
			Where("payment_id = ? AND entry_type = ?", id, "PAYMENT").Count(&ledgerCount).Error; err != nil {
			return err
		}
		if ledgerCount != 1 {
			return errf("payment ledger entry is missing or inconsistent; cannot safely delete payment")
		}
		var entry models.LedgerEntry
		if err := tx.Where("payment_id = ? AND entry_type = ?", id, "PAYMENT").First(&entry).Error; err != nil {
			return errf("payment ledger entry not found; cannot safely delete payment")
		}
		if err := tx.Delete(&entry).Error; err != nil {
			return err
		}
		return tx.Delete(&payment).Error
	})
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func parsePaymentDate(value string) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return time.Now().UTC(), nil
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed, nil
	}
	if parsed, err := time.Parse("2006-01-02", value); err == nil {
		return parsed, nil
	}
	return time.Time{}, errf("invalid date")
}

func (a *API) EmployeeLedger(c *gin.Context) {
	u := auth.MustUser(c)
	eid, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if u.Role == "installer" || u.Role == "helper" {
		if u.EmployeeID == nil || *u.EmployeeID != eid {
			c.JSON(http.StatusForbidden, gin.H{"error": "cannot view another employee ledger"})
			return
		}
	} else if !auth.IsAdmin(u.Role) && u.Role != "accountant" {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	a.writeLedger(c, eid)
}

func (a *API) MyLedger(c *gin.Context) {
	u := auth.MustUser(c)
	if u.EmployeeID == nil {
		c.JSON(http.StatusOK, gin.H{"entries": []any{}, "balancePaise": 0})
		return
	}
	a.writeLedger(c, *u.EmployeeID)
}

func (a *API) writeLedger(c *gin.Context, eid uuid.UUID) {
	var emp models.Employee
	if err := a.db(c).First(&emp, "id = ?", eid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "employee not found"})
		return
	}
	var rows []models.LedgerEntry
	if err := a.db(c).Where("employee_id = ?", eid).Order("occurred_at ASC, created_at ASC").Find(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	bal := emp.OpeningBalancePaise
	entries := []gin.H{}
	if emp.OpeningBalancePaise != 0 {
		entries = append(entries, gin.H{"type": "OPENING", "amountPaise": emp.OpeningBalancePaise, "description": "Opening balance", "balancePaise": bal})
	}
	for _, e := range rows {
		bal += e.AmountPaise
		entries = append(entries, gin.H{
			"id": e.ID, "type": e.EntryType, "amountPaise": e.AmountPaise, "description": e.Description,
			"siteId": e.SiteID, "occurredAt": e.OccurredAt, "balancePaise": bal,
			"createdBy": e.CreatedBy, "createdAt": e.CreatedAt,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"employeeId": eid, "fullName": emp.FullName, "employeeCode": emp.EmployeeCode,
		"openingBalancePaise": emp.OpeningBalancePaise, "balancePaise": bal, "entries": entries,
	})
}
