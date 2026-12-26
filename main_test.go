package main

import "testing"

func TestParseMinutes(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    int
		wantErr bool
	}{
		{name: "zero", args: []string{"0"}, want: 0},
		{name: "positive", args: []string{"135"}, want: 135},
		{name: "missing", wantErr: true},
		{name: "extra", args: []string{"1", "2"}, wantErr: true},
		{name: "negative", args: []string{"-1"}, wantErr: true},
		{name: "fraction", args: []string{"1.5"}, wantErr: true},
		{name: "text", args: []string{"abc"}, wantErr: true},
		{name: "overflow", args: []string{"999999999999999999999"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseMinutes(tt.args)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("parseMinutes(%q) = (%d, %v), want %d, wantErr %t",
					tt.args, got, err, tt.want, tt.wantErr)
			}
		})
	}
}
