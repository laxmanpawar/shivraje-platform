package platform

import (
	"regexp"
	"strings"
)

var mobileRE = regexp.MustCompile(`^\d{10}$`)

func CanonicalCapacity(raw string) string {
	s := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(raw), " ", ""))
	switch {
	case strings.Contains(s, "10"):
		return "10HP"
	case strings.Contains(s, "7.5"):
		return "7.5HP"
	case strings.Contains(s, "3HP") || strings.HasPrefix(s, "3"):
		return "3HP"
	case strings.Contains(s, "5HP") || strings.HasPrefix(s, "5"):
		return "5HP"
	default:
		return ""
	}
}

func ValidMobile(s string) bool {
	return mobileRE.MatchString(strings.TrimSpace(s))
}

func RupeesToPaise(rupees float64) int64 {
	return int64(rupees*100 + 0.5)
}

func PaiseToRupees(p int64) float64 {
	return float64(p) / 100.0
}
