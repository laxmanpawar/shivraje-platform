package app

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shivraje/platform/api/internal/models"
)

func strPtr(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func siteJSON(s models.Site) gin.H {
	h := gin.H{
		"id": s.ID, "projectNo": s.ProjectNo, "beneficiaryId": s.BeneficiaryID,
		"beneficiaryName": s.BeneficiaryName, "contactNo": s.ContactNo, "city": s.City,
		"tehsil": s.Tehsil, "address": s.Address, "aging": s.Aging,
		"pumpCapacity": s.PumpCapacity, "status": s.Status, "createdAt": s.CreatedAt,
		"updatedAt": s.UpdatedAt, "createdBy": s.CreatedBy, "updatedBy": s.UpdatedBy,
	}
	if s.CompletionDate != nil {
		h["completionDate"] = s.CompletionDate.Format("2006-01-02")
	}
	return h
}

func parseDate(s string) *time.Time {
	if s == "" {
		return nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return &t
	}
	if t, err := time.Parse("02-01-2006", s); err == nil {
		return &t
	}
	return nil
}

type simpleErr string

func (e simpleErr) Error() string { return string(e) }
func errf(s string) error         { return simpleErr(s) }

func parseIDList(raw []string) ([]uuid.UUID, error) {
	if len(raw) == 0 {
		return nil, errf("select at least one row")
	}
	out := make([]uuid.UUID, 0, len(raw))
	for _, s := range raw {
		id, err := uuid.Parse(strings.TrimSpace(s))
		if err != nil {
			return nil, errf("invalid id")
		}
		out = append(out, id)
	}
	return out, nil
}

func bindIDs(c *gin.Context) ([]uuid.UUID, bool) {
	var body struct {
		IDs []string `json:"ids"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "select at least one row"})
		return nil, false
	}
	ids, err := parseIDList(body.IDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return nil, false
	}
	return ids, true
}

func writeDeleteError(c *gin.Context, err error) {
	msg := err.Error()
	status := http.StatusBadRequest
	if strings.Contains(msg, "not found") {
		status = http.StatusNotFound
	}
	if strings.Contains(msg, "cannot") {
		status = http.StatusConflict
	}
	c.JSON(status, gin.H{"error": msg})
}
