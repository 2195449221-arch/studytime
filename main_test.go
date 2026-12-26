package main

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 当地已是周一，UTC 仍是上周日。默认查询应使用当地日期。
var mondayMorning = time.Date(2026, 12, 28, 0, 15, 0, 0, time.FixedZone("UTC+8", 8*60*60))

func isolatedDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "学习记录")
	t.Setenv("STUDYTIME_DIR", dir)
	return dir
}

func mustRun(t *testing.T, args ...string) string {
	t.Helper()
	output, err := run(args, mondayMorning)
	if err != nil {
		t.Fatalf("run(%q): %v", args, err)
	}
	return output
}

func TestQuickReportAndQueriesDoNotWrite(t *testing.T) {
	dir := isolatedDir(t)
	if got := mustRun(t, "135"); got != "本周学习 2 小时 15 分钟" {
		t.Fatal(got)
	}
	if got := mustRun(t, "25", "35", "75"); got != "本周学习统计\n学习次数：3 次\n累计时长：2 小时 15 分钟\n最长学习：1 小时 15 分钟" {
		t.Fatal(got)
	}
	if got := mustRun(t, "history"); got != "没有符合条件的学习记录" {
		t.Fatal(got)
	}
	if got := mustRun(t, "week"); !strings.Contains(got, "学习次数：0 次") {
		t.Fatal(got)
	}
	if got := mustRun(t, "path"); got != dir {
		t.Fatal(got)
	}
	for _, args := range [][]string{{"help"}, {"-h"}, {"week", "--help"}} {
		if got := mustRun(t, args...); got != usage {
			t.Fatal(got)
		}
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("只读命令不应创建数据目录")
	}
}

func TestRejectedCommandsDoNotWrite(t *testing.T) {
	dir := isolatedDir(t)
	for _, args := range [][]string{
		nil, {"25", "abc", "75"}, {"add"}, {"add", "20", "-1"},
		{"add", "25", "abc", "75"}, {"add", strconv.Itoa(math.MaxInt), "1"},
		{"add", "-date", "2026-02-29", "10"}, {"add", "-topic", "a\nb", "25"},
		{"history", "-from", "2026-12-28", "-to", "2026-12-27"},
		{"history", "-limit", "-1"}, {"history", "-from", "bad"},
		{"week", "-date", "2026-1-9"}, {"week", "-unknown"}, {"week", "123"}, {"path", "abc"},
	} {
		if out, err := run(args, mondayMorning); out != "" || err == nil {
			t.Errorf("run(%q) = %q, %v", args, out, err)
		}
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("无效命令不应创建数据目录")
	}
}

func TestHistory(t *testing.T) {
	isolatedDir(t)
	mustRun(t, "add", "-topic", "Go", "25", "0", "25")
	mustRun(t, "add", "-date", "2027-01-01", "-topic", "Go Web", "90")
	mustRun(t, "add", "-date", "2026-12-27", "30")
	if got := mustRun(t, "history", "-limit", "2"); got != "2027-01-01  1 小时 30 分钟  Go Web\n2026-12-28  0 小时 25 分钟  Go" {
		t.Fatal(got)
	}
	got := mustRun(t, "history", "-from", "2026-12-28", "-to", "2026-12-28")
	want := "2026-12-28  0 小时 25 分钟  Go\n2026-12-28  0 小时 0 分钟  Go\n2026-12-28  0 小时 25 分钟  Go"
	if got != want || mustRun(t, "history", "-topic", "Go") != want {
		t.Fatal(got)
	}
}

func TestWeekCrossesYear(t *testing.T) {
	isolatedDir(t)
	mustRun(t, "add", "-date", "2026-12-27", "999")
	mustRun(t, "add", "-topic", "Go", "25", "35")
	mustRun(t, "add", "-topic", "SQL", "0")
	mustRun(t, "add", "-date", "2027-01-03", "-topic", "Go", "75")
	mustRun(t, "add", "-date", "2027-01-04", "999")
	got := mustRun(t, "week")
	want := `学习周报  2026-12-28 至 2027-01-03
学习次数：4 次
累计时长：2 小时 15 分钟
最长学习：1 小时 15 分钟

2026-12-28  周一  3 次  1 小时 0 分钟
2026-12-29  周二  0 次  0 小时 0 分钟
2026-12-30  周三  0 次  0 小时 0 分钟
2026-12-31  周四  0 次  0 小时 0 分钟
2027-01-01  周五  0 次  0 小时 0 分钟
2027-01-02  周六  0 次  0 小时 0 分钟
2027-01-03  周日  1 次  1 小时 15 分钟`
	if got != want || mustRun(t, "week", "-date", "2027-01-03") != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if got := mustRun(t, "week", "-topic", "Go"); !strings.Contains(got, "学习次数：3 次") {
		t.Fatal(got)
	}
}

func TestWeekOverflowAcrossBatches(t *testing.T) {
	isolatedDir(t)
	mustRun(t, "add", strconv.Itoa(math.MaxInt))
	mustRun(t, "add", "1")
	if got, err := run([]string{"week"}, mondayMorning); got != "" || err == nil {
		t.Fatalf("got %q, %v", got, err)
	}
}
