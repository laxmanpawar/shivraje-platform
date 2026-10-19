package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequireRolesAllowsAdminAcrossRoleRestrictions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tt := range []struct {
		role       string
		statusCode int
	}{
		{role: "admin", statusCode: http.StatusNoContent},
		{role: "owner", statusCode: http.StatusNoContent},
		{role: "helper", statusCode: http.StatusForbidden},
	} {
		t.Run(tt.role, func(t *testing.T) {
			router := gin.New()
			router.Use(func(c *gin.Context) {
				c.Set("user", User{Role: tt.role})
				c.Next()
			})
			router.GET("/", RequireRoles("accountant"), func(c *gin.Context) {
				c.Status(http.StatusNoContent)
			})

			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			router.ServeHTTP(response, request)
			if response.Code != tt.statusCode {
				t.Fatalf("status = %d, want %d", response.Code, tt.statusCode)
			}
		})
	}
}
