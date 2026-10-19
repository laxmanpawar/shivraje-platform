package app

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type pageQuery struct {
	Page     int
	PageSize int
	Sort     string
	Desc     bool
	Q        string
	Columns  map[string]string
}

func readPage(c *gin.Context, sorts map[string]string, fallback string, fallbackDesc bool) pageQuery {
	p := pageQuery{Page: 1, PageSize: 10, Sort: sorts[fallback], Desc: fallbackDesc, Columns: map[string]string{}}
	if v, err := strconv.Atoi(c.Query("page")); err == nil && v > 0 {
		p.Page = v
	}
	if v, err := strconv.Atoi(c.Query("pageSize")); err == nil && v > 0 {
		p.PageSize = v
	}
	if p.PageSize > 1000 {
		p.PageSize = 1000
	}
	if col, ok := sorts[c.Query("sort")]; ok {
		p.Sort = col
		p.Desc = strings.EqualFold(c.Query("order"), "desc")
	}
	p.Q = strings.TrimSpace(c.Query("q"))
	for key, col := range sorts {
		if v := strings.TrimSpace(c.Query("col." + key)); v != "" {
			p.Columns[col] = v
		}
	}
	return p
}

func likePattern(s string) string {
	s = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.ToLower(s))
	return "%" + s + "%"
}

func applySearch(q *gorm.DB, columns []string, term string) *gorm.DB {
	term = strings.TrimSpace(term)
	if term == "" || len(columns) == 0 {
		return q
	}
	parts := make([]string, len(columns))
	args := make([]any, len(columns))
	like := likePattern(term)
	for i, col := range columns {
		parts[i] = "LOWER(COALESCE(CAST(" + col + " AS TEXT), '')) LIKE ? ESCAPE '\\'"
		args[i] = like
	}
	return q.Where(strings.Join(parts, " OR "), args...)
}

func applyColumnFilters(q *gorm.DB, filters map[string]string) *gorm.DB {
	for col, value := range filters {
		q = q.Where("LOWER(COALESCE(CAST("+col+" AS TEXT), '')) LIKE ? ESCAPE '\\'", likePattern(value))
	}
	return q
}

func countRows(q *gorm.DB) (int64, error) {
	var n int64
	err := q.Session(&gorm.Session{}).Count(&n).Error
	return n, err
}

func pageJSON(total, totalAll int64, page, pageSize int) gin.H {
	return gin.H{"total": total, "totalAll": totalAll, "page": page, "pageSize": pageSize}
}

func (p pageQuery) order() clause.OrderByColumn {
	col := clause.Column{Name: p.Sort}
	if table, name, ok := strings.Cut(p.Sort, "."); ok {
		col = clause.Column{Table: table, Name: name}
	}
	return clause.OrderByColumn{Column: col, Desc: p.Desc}
}

func (p pageQuery) offset() int {
	return (p.Page - 1) * p.PageSize
}
