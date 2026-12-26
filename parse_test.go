package main

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestParseSessions(t *testing.T) {
	maximum := strconv.Itoa(math.MaxInt)
	tests := []struct {
		name    string
		args    []string
		want    []int
		problem string
	}{
		{"none", nil, nil, "至少"},
		{"zero", []string{"0"}, []int{0}, ""},
		{"one", []string{"135"}, []int{135}, ""},
		{"two", []string{"1", "2"}, []int{1, 2}, ""},
		{"many", []string{"25", "35", "75"}, []int{25, 35, 75}, ""},
		{"duplicates", []string{"30", "0", "30"}, []int{30, 0, 30}, ""},
		{"bad middle", []string{"25", "abc", "75"}, nil, "第 2 个参数"},
		{"negative", []string{"25", "-1", "75"}, nil, "第 2 个参数"},
		{"fraction", []string{"1.5"}, nil, "第 1 个参数"},
		{"blank", []string{""}, nil, "第 1 个参数"},
		{"out of range", []string{maximum + "0"}, nil, "第 1 个参数"},
		{"at limit", []string{maximum, "0"}, []int{math.MaxInt, 0}, ""},
		{"sum overflow", []string{maximum, "1"}, nil, "第 2 个参数"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseSessions(tt.args)
			if tt.problem != "" {
				if got != nil || err == nil || !strings.Contains(err.Error(), tt.problem) {
					t.Fatalf("parseSessions(%q) = (%v, %v), want nil and error containing %q", tt.args, got, err, tt.problem)
				}
				return
			}
			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("parseSessions(%q) = (%v, %v), want %v", tt.args, got, err, tt.want)
			}
		})
	}
}
