package main

import (
	"slices"
	"testing"
)

func TestSummarize(t *testing.T) {
	tests := []struct {
		sessions []int
		want     studyStats
	}{
		{nil, studyStats{}},
		{[]int{25, 35, 75}, studyStats{count: 3, totalMinutes: 135, longestMinutes: 75}},
		{[]int{55}, studyStats{count: 1, totalMinutes: 55, longestMinutes: 55}},
		{[]int{0}, studyStats{count: 1, totalMinutes: 0, longestMinutes: 0}},
		{[]int{75, 0, 25, 35}, studyStats{count: 4, totalMinutes: 135, longestMinutes: 75}},
		{[]int{30, 30}, studyStats{count: 2, totalMinutes: 60, longestMinutes: 30}},
		{[]int{}, studyStats{count: 0, totalMinutes: 0, longestMinutes: 0}},
	}

	for _, tt := range tests {
		back_up := slices.Clone(tt.sessions)
		got := summarize(tt.sessions)
		if !slices.Equal(tt.sessions, back_up) {
			t.Errorf("summarize mutated input slice: got %v, want %v", tt.sessions, back_up)
		}
		if got != tt.want {
			t.Errorf("summarize(%v) = %+v, want %+v", tt.sessions, got, tt.want)
		}
	}
}
