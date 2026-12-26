package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

func formatStats(s studyStats) string {
	return fmt.Sprintf("学习次数：%d 次\n累计时长：%s\n最长学习：%s",
		s.count, formatDuration(s.totalMinutes), formatDuration(s.longestMinutes))
}

func history(dir, from, to, topic string, limit int) (string, error) {
	for _, date := range []string{from, to} {
		if date != "" {
			if _, err := parseDate(date); err != nil {
				return "", err
			}
		}
	}
	if to != "" && from > to {
		return "", errors.New("起始日期不能晚于结束日期")
	}
	if limit < 0 {
		return "", errors.New("显示条数不能为负数")
	}
	batches, err := loadBatches(dir)
	if err != nil {
		return "", err
	}
	var rows []string
	for _, b := range batches {
		if b.Date < from || (to != "" && b.Date > to) || (topic != "" && b.Topic != topic) {
			continue
		}
		for _, minutes := range b.Minutes {
			row := b.Date + "  " + formatDuration(minutes)
			if b.Topic != "" {
				row += "  " + b.Topic
			}
			rows = append(rows, row)
			if limit > 0 && len(rows) == limit {
				return strings.Join(rows, "\n"), nil
			}
		}
	}
	if len(rows) == 0 {
		return "没有符合条件的学习记录", nil
	}
	return strings.Join(rows, "\n"), nil
}

func weekReport(dir string, day time.Time, topic string) (string, error) {
	daysSinceMonday := (int(day.Weekday()) + 6) % 7
	monday := day.AddDate(0, 0, -daysSinceMonday)
	var dates [7]string
	for i := range dates {
		dates[i] = monday.AddDate(0, 0, i).Format(time.DateOnly)
	}
	batches, err := loadBatches(dir)
	if err != nil {
		return "", err
	}
	var week studyStats
	var days [7]studyStats
	for _, b := range batches {
		i := slices.Index(dates[:], b.Date)
		if i < 0 || (topic != "" && b.Topic != topic) {
			continue
		}
		stats := summarize(b.Minutes)
		// 单个批次已通过校验，跨批次相加仍可能溢出。
		if stats.totalMinutes > math.MaxInt-week.totalMinutes {
			return "", errors.New("本周累计分钟数超出 int 范围")
		}
		week.count += stats.count
		week.totalMinutes += stats.totalMinutes
		week.longestMinutes = max(week.longestMinutes, stats.longestMinutes)
		days[i].count += stats.count
		days[i].totalMinutes += stats.totalMinutes
	}
	var out strings.Builder
	fmt.Fprintf(&out, "学习周报  %s 至 %s", dates[0], dates[6])
	if topic != "" {
		fmt.Fprintf(&out, "  %s", topic)
	}
	fmt.Fprintf(&out, "\n%s\n", formatStats(week))
	names := [...]string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"}
	for i, date := range dates {
		fmt.Fprintf(&out, "\n%s  %s  %d 次  %s", date, names[i], days[i].count, formatDuration(days[i].totalMinutes))
	}
	return out.String(), nil
}
