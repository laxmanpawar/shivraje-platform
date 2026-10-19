package app

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSiteDateBounds(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		wantStart string
		wantEnd   string
		wantError bool
	}{
		{name: "no bounds"},
		{name: "valid range", query: "?startDate=2025-01-01&endDate=2025-01-31", wantStart: "2025-01-01", wantEnd: "2025-01-31"},
		{name: "invalid date", query: "?startDate=2025-02-30", wantError: true},
		{name: "reversed range", query: "?startDate=2025-02-01&endDate=2025-01-31", wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = httptest.NewRequest("GET", "/sites"+tt.query, nil)
			start, end, err := siteDateBounds(ctx)
			if (err != nil) != tt.wantError {
				t.Fatalf("error = %v, wantError %t", err, tt.wantError)
			}
			if err == nil && (start != tt.wantStart || end != tt.wantEnd) {
				t.Errorf("bounds = %q to %q, want %q to %q", start, end, tt.wantStart, tt.wantEnd)
			}
		})
	}
}
