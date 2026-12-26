package main

import "testing"

func TestFormatDuration(t *testing.T) {
	got := formatDuration(135)
	want := "135 分钟"
	if got != want {
		t.Errorf("formatDuration(135) = %q, want %q", got, want)
	}
}
