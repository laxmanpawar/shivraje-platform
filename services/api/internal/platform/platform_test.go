package platform

import "testing"

func TestCanonicalCapacity(t *testing.T) {
	cases := map[string]string{
		"3HP-DC":   "3HP",
		"5HP":      "5HP",
		"7.5HP-DC": "7.5HP",
		"10HP":     "10HP",
		"10 HP":    "10HP",
		"unknown":  "",
	}
	for in, want := range cases {
		if got := CanonicalCapacity(in); got != want {
			t.Fatalf("%s: got %s want %s", in, got, want)
		}
	}
}
