package app

import (
	"reflect"
	"testing"
)

func TestSplitEarning(t *testing.T) {
	tests := []struct {
		total int64
		count int
		want  []int64
	}{
		{total: 100, count: 2, want: []int64{50, 50}},
		{total: 101, count: 2, want: []int64{51, 50}},
		{total: 10, count: 3, want: []int64{4, 3, 3}},
		{total: 10, count: 0, want: nil},
	}
	for _, tt := range tests {
		if got := splitEarning(tt.total, tt.count); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("splitEarning(%d, %d) = %v, want %v", tt.total, tt.count, got, tt.want)
		}
	}
}
