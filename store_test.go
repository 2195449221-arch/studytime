package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestHistoryOrderAndInvalidBatch(t *testing.T) {
	dir := isolatedDir(t)
	mustRun(t, "add", "12")
	if _, err := run([]string{"add", "25", "bad"}, mondayMorning); err == nil {
		t.Fatal("expected invalid batch to fail")
	}
	if _, err := run([]string{"add", "22", "33"}, mondayMorning.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"studytime-interrupted.tmp", "unrelated.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	want := "2026-12-28  0 小时 22 分钟\n2026-12-28  0 小时 33 分钟\n2026-12-28  0 小时 12 分钟"
	if got := mustRun(t, "history"); got != want {
		t.Fatal(got)
	}
}

func TestCorruptRecordIsReported(t *testing.T) {
	dir := isolatedDir(t)
	mustRun(t, "add", "10")
	file := "studytime-bad.json"
	for _, raw := range []string{
		`{`, `{}`, `{"date":"2026-02-30","minutes":[1]}`,
		`{"date":"2026-12-28","minutes":[null]}`,
		`{"date":"2026-12-28","minutes":[1,-2]}`,
		`{"date":"2026-12-28","topic":"abc\nxyz","minutes":[1]}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		for _, command := range []string{"history", "week"} {
			got, err := run([]string{command}, mondayMorning)
			if got != "" || err == nil || !strings.Contains(err.Error(), file) {
				t.Errorf("%s with %q: got %q, %v", command, raw, got, err)
			}
		}
	}
}

func TestInvalidStoragePath(t *testing.T) {
	dir := isolatedDir(t)
	if err := os.WriteFile(dir, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "1"}, {"history"}, {"week"}} {
		if got, err := run(args, mondayMorning); got != "" || err == nil {
			t.Errorf("%q: got %q, %v", args, got, err)
		}
	}
	if b, err := os.ReadFile(dir); err != nil || string(b) != "keep" {
		t.Fatal("the existing file was changed")
	}
	t.Setenv("STUDYTIME_DIR", "")
	if _, err := dataDir(); err == nil {
		t.Fatal("an explicitly empty storage path should fail")
	}
}

func TestConcurrentSaves(t *testing.T) {
	dir := isolatedDir(t)
	const writers = 12
	t.Run("writers", func(t *testing.T) {
		for i := range writers {
			t.Run(strconv.Itoa(i), func(t *testing.T) {
				t.Parallel()
				b := batch{Date: "2026-12-28", Minutes: []int{i}}
				if err := saveBatch(dir, b, mondayMorning); err != nil {
					t.Fatal(err)
				}
			})
		}
	})
	batches, err := loadBatches(dir)
	if err != nil || len(batches) != writers {
		t.Fatalf("got %d batches, err=%v", len(batches), err)
	}
	seen := map[int]bool{}
	for _, b := range batches {
		seen[b.Minutes[0]] = true
	}
	for i := range writers {
		if !seen[i] {
			t.Errorf("missing batch %d", i)
		}
	}
}
