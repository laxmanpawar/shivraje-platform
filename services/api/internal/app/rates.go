package app

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shivraje/platform/api/internal/models"
	"github.com/shivraje/platform/api/internal/platform"
	"gorm.io/gorm"
)

var templateSorts = map[string]string{
	"name":      "rate_templates.name",
	"version":   "rate_template_versions.version",
	"createdAt": "rate_templates.created_at",
}

func (a *API) ListTemplates(c *gin.Context) {
	if c.Query("page") == "" && c.Query("pageSize") == "" {
		var tpls []models.RateTemplate
		if err := a.db(c).Order("name").Find(&tpls).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		out := []gin.H{}
		for _, t := range tpls {
			var v models.RateTemplateVersion
			if err := a.db(c).Where("template_id = ? AND is_current = ?", t.ID, true).First(&v).Error; err != nil {
				continue
			}
			out = append(out, templateJSON(t, v, a.rulesFor(c, v.ID)))
		}
		c.JSON(http.StatusOK, gin.H{"templates": out})
		return
	}
	page := readPage(c, templateSorts, "name", false)
	filtered := a.templatesQuery(c, page, true)
	total, err := countRows(filtered)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	totalAll, err := countRows(a.templatesQuery(c, page, false))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var tpls []models.RateTemplate
	if err := filtered.Order(page.order()).Offset(page.offset()).Limit(page.PageSize).Find(&tpls).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	out := []gin.H{}
	for _, t := range tpls {
		var v models.RateTemplateVersion
		if err := a.db(c).Where("template_id = ? AND is_current = ?", t.ID, true).First(&v).Error; err != nil {
			continue
		}
		out = append(out, templateJSON(t, v, a.rulesFor(c, v.ID)))
	}
	body := pageJSON(total, totalAll, page.Page, page.PageSize)
	body["templates"] = out
	c.JSON(http.StatusOK, body)
}

func (a *API) templatesQuery(c *gin.Context, page pageQuery, withSearch bool) *gorm.DB {
	q := a.db(c).Model(&models.RateTemplate{}).
		Joins("JOIN rate_template_versions ON rate_template_versions.template_id = rate_templates.id AND rate_template_versions.is_current = ?", true)
	if !withSearch {
		return q
	}
	q = applySearch(q, []string{"rate_templates.name", "CAST(rate_template_versions.version AS TEXT)"}, page.Q)
	q = applyColumnFilters(q, page.Columns)
	if rules := strings.TrimSpace(c.Query("col.rules")); rules != "" {
		like := likePattern(rules)
		q = q.Where(`EXISTS (
			SELECT 1 FROM rate_template_capacity_rules r
			WHERE r.version_id = rate_template_versions.id
			  AND LOWER(r.capacity) LIKE ? ESCAPE '\'
		)`, like)
	}
	return q
}

func templateJSON(t models.RateTemplate, v models.RateTemplateVersion, rules []gin.H) gin.H {
	return gin.H{
		"id": t.ID, "name": t.Name, "currentVersionId": v.ID, "version": v.Version,
		"rules": rules, "createdAt": t.CreatedAt, "createdBy": t.CreatedBy,
	}
}

func (a *API) CreateTemplate(c *gin.Context) {
	var body rateTemplateInput
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if err := validateRateTemplate(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var tpl models.RateTemplate
	var ver models.RateTemplateVersion
	err := a.db(c).Transaction(func(tx *gorm.DB) error {
		tpl = models.RateTemplate{Name: strings.TrimSpace(body.Name)}
		if err := tx.Create(&tpl).Error; err != nil {
			return err
		}
		ver = models.RateTemplateVersion{TemplateID: tpl.ID, Version: 1, IsCurrent: true}
		if err := tx.Create(&ver).Error; err != nil {
			return err
		}
		for _, rule := range body.Rules {
			if err := tx.Create(&models.RateTemplateCapacityRule{
				VersionID: ver.ID, Capacity: rule.Capacity,
				SitePoolPaise: rule.SitePoolPaise, HelperSharePaise: rule.HelperSharePaise,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": tpl.ID, "versionId": ver.ID})
}

type rateTemplateInput struct {
	Name  string `json:"name"`
	Rules []struct {
		Capacity         string `json:"capacity"`
		SitePoolPaise    int64  `json:"sitePoolPaise"`
		HelperSharePaise int64  `json:"helperSharePaise"`
	} `json:"rules"`
}

func validateRateTemplate(body *rateTemplateInput) error {
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" || len(body.Rules) == 0 {
		return errf("name and at least one rate rule are required")
	}
	seen := make(map[string]bool, len(body.Rules))
	for i := range body.Rules {
		rule := &body.Rules[i]
		rule.Capacity = platform.CanonicalCapacity(rule.Capacity)
		if rule.Capacity == "" {
			return errf("invalid rate capacity")
		}
		if seen[rule.Capacity] {
			return errf("duplicate rate capacity " + rule.Capacity)
		}
		seen[rule.Capacity] = true
		if rule.SitePoolPaise < 0 || rule.HelperSharePaise < 0 {
			return errf("rate amounts cannot be negative")
		}
		if rule.HelperSharePaise > rule.SitePoolPaise {
			return errf("helper share cannot exceed pool")
		}
	}
	return nil
}

func (a *API) UpdateTemplate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body rateTemplateInput
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if err := validateRateTemplate(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var versionID uuid.UUID
	err = a.db(c).Transaction(func(tx *gorm.DB) error {
		var template models.RateTemplate
		if err := tx.First(&template, "id = ?", id).Error; err != nil {
			return errf("rate card not found")
		}
		var current models.RateTemplateVersion
		if err := tx.Where("template_id = ? AND is_current = ?", id, true).First(&current).Error; err != nil {
			return errf("current rate version not found")
		}
		var maxVersion int
		if err := tx.Model(&models.RateTemplateVersion{}).Where("template_id = ?", id).
			Select("COALESCE(MAX(version), 0)").Scan(&maxVersion).Error; err != nil {
			return err
		}
		if err := tx.Model(&template).Update("name", body.Name).Error; err != nil {
			return err
		}
		if err := tx.Model(&current).Update("is_current", false).Error; err != nil {
			return err
		}
		next := models.RateTemplateVersion{TemplateID: id, Version: maxVersion + 1, IsCurrent: true}
		if err := tx.Create(&next).Error; err != nil {
			return err
		}
		versionID = next.ID
		for _, rule := range body.Rules {
			if err := tx.Create(&models.RateTemplateCapacityRule{
				VersionID: next.ID, Capacity: rule.Capacity,
				SitePoolPaise: rule.SitePoolPaise, HelperSharePaise: rule.HelperSharePaise,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": id, "versionId": versionID})
}

func (a *API) DeleteTemplate(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	err = a.db(c).Transaction(func(tx *gorm.DB) error {
		var template models.RateTemplate
		if err := tx.First(&template, "id = ?", id).Error; err != nil {
			return errf("rate card not found")
		}
		var assignments int64
		if err := tx.Model(&models.Assignment{}).
			Where("rate_template_version_id IN (?)",
				tx.Model(&models.RateTemplateVersion{}).Select("id").Where("template_id = ?", id)).
			Count(&assignments).Error; err != nil {
			return err
		}
		if assignments > 0 {
			return errf("rate card has assignment history and cannot be deleted")
		}
		versions := tx.Model(&models.RateTemplateVersion{}).Select("id").Where("template_id = ?", id)
		if err := tx.Where("version_id IN (?)", versions).Delete(&models.RateTemplateCapacityRule{}).Error; err != nil {
			return err
		}
		if err := tx.Where("template_id = ?", id).Delete(&models.RateTemplateVersion{}).Error; err != nil {
			return err
		}
		return tx.Delete(&template).Error
	})
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (a *API) rulesFor(c *gin.Context, vid uuid.UUID) []gin.H {
	var rules []models.RateTemplateCapacityRule
	_ = a.db(c).Where("version_id = ?", vid).Order("capacity").Find(&rules).Error
	out := []gin.H{}
	for _, r := range rules {
		out = append(out, gin.H{"capacity": r.Capacity, "sitePoolPaise": r.SitePoolPaise, "helperSharePaise": r.HelperSharePaise})
	}
	return out
}

func (a *API) rule(c *gin.Context, vid uuid.UUID, cap string) (int64, int64, error) {
	var r models.RateTemplateCapacityRule
	if err := a.db(c).Where("version_id = ? AND capacity = ?", vid, cap).First(&r).Error; err != nil {
		return 0, 0, errf("no rate rule for capacity " + cap)
	}
	return r.SitePoolPaise, r.HelperSharePaise, nil
}
