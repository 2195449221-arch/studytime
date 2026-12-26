package main

import "testing"

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		minutes int
		want    string
	}{
		{0, "0 小时 0 分钟"},
		{59, "0 小时 59 分钟"},
		{60, "1 小时 0 分钟"},
		{61, "1 小时 1 分钟"},
		{135, "2 小时 15 分钟"},
	}

	for _, tt := range tests {
		got := formatDuration(tt.minutes)

		if got != tt.want {
			t.Errorf("formatDuration(%d) = %q, want %q",
				tt.minutes, got, tt.want)
		}
	}
}
