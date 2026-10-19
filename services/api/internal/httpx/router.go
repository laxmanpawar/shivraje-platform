package httpx

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/shivraje/platform/api/internal/app"
	"github.com/shivraje/platform/api/internal/auth"
	"github.com/shivraje/platform/api/internal/config"
	"github.com/shivraje/platform/api/internal/store"
)

func New(cfg config.Config, st *store.Store) *gin.Engine {
	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.CORSOrigin, "http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Idempotency-Key", "X-Idempotency-Key"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	authSvc := &auth.Service{Store: st, JWTSecret: []byte(cfg.JWTSecret)}
	api := app.New(st)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	v1 := r.Group("/api/v1")
	v1.POST("/auth/login", authSvc.Login)
	v1.POST("/auth/refresh", authSvc.Refresh)

	authed := v1.Group("")
	authed.Use(authSvc.Middleware())
	authed.GET("/auth/me", authSvc.Me)
	authed.POST("/auth/logout", authSvc.Logout)

	authed.GET("/me/sites", api.MySites)
	authed.GET("/me/ledger", api.MyLedger)
	authed.GET("/sites/:id", api.GetSite)
	authed.POST("/sites/:id/start", api.StartSite)
	authed.POST("/sites/:id/block", api.BlockSite)
	authed.POST("/sites/:id/resume", api.ResumeSite)
	authed.POST("/sites/:id/complete", api.CompleteSite)

	ops := authed.Group("")
	ops.Use(auth.RequireRoles("owner", "coordinator"))
	ops.GET("/dashboard", api.Dashboard)
	ops.GET("/sites", api.ListSites)
	ops.POST("/sites", api.CreateSite)
	ops.PUT("/sites/:id", api.UpdateSite)
	ops.DELETE("/sites/:id", api.DeleteSite)
	ops.POST("/sites/bulk-delete", api.DeleteSites)
	ops.GET("/sites/import-template", api.SiteImportTemplate)
	ops.POST("/sites/imports", api.ImportSites)
	ops.POST("/employees", api.CreateEmployee)
	ops.PUT("/employees/:id", api.UpdateEmployee)
	ops.DELETE("/employees/:id", api.DeleteEmployee)
	ops.POST("/employees/bulk-delete", api.DeleteEmployees)
	ops.GET("/rate-templates", api.ListTemplates)
	ops.POST("/rate-templates", api.CreateTemplate)
	ops.PUT("/rate-templates/:id", api.UpdateTemplate)
	ops.DELETE("/rate-templates/:id", api.DeleteTemplate)
	ops.POST("/assignments/wage-preview", api.WagePreview)
	ops.POST("/sites/:id/assign", api.AssignSite)

	owner := authed.Group("")
	owner.Use(auth.RequireRoles("owner"))
	owner.POST("/history-import", api.ImportHistoryWorkbook)
	owner.POST("/sites/:id/approve", api.ApproveSite)
	owner.POST("/sites/:id/reject", api.RejectSite)

	directory := authed.Group("")
	directory.Use(auth.RequireRoles("owner", "coordinator", "accountant"))
	directory.GET("/employees", api.ListEmployees)

	finance := authed.Group("")
	finance.Use(auth.RequireRoles("owner", "accountant"))
	finance.GET("/payments", api.ListPayments)
	finance.POST("/payments", api.CreatePayment)
	finance.PUT("/payments/:id", api.UpdatePayment)
	finance.DELETE("/payments/:id", api.DeletePayment)
	finance.GET("/employees/:id/ledger", api.EmployeeLedger)
	finance.GET("/reports/earnings", api.ReportsEarnings)

	return r
}
