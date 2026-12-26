package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"
)

const usage = `studytime · 学习时长

只计算，不保存
  studytime 135
  studytime 25 35 75

记录与查询
  studytime add [-date 日期] [-topic 主题] 分钟数 [分钟数 ...]
  studytime history [-from 起日] [-to 止日] [-topic 主题] [-limit 条数]
  studytime week [-date 周内任意日期] [-topic 主题]
  studytime path

日期格式为 YYYY-MM-DD，默认使用本地今天。周报从周一到周日。
选项放在分钟数之前。示例：studytime add -topic Go 25 35 75`

func run(args []string, now time.Time) (string, error) {
	if len(args) == 0 {
		return "", errors.New("请输入分钟数或子命令，使用 studytime help 查看用法")
	}
	command := args[0]
	switch command {
	case "help", "--help", "-h":
		return usage, nil
	case "path":
		if len(args) != 1 {
			return "", errors.New("用法：studytime path")
		}
		return dataDir()
	case "add", "history", "week":
		// 这些命令共享主题筛选和存储目录。
	default:
		return quickReport(args)
	}

	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var topic, date, from, to string
	var limit int
	flags.StringVar(&topic, "topic", "", "学习主题")
	if command == "history" {
		flags.StringVar(&from, "from", "", "起始日期")
		flags.StringVar(&to, "to", "", "结束日期")
		flags.IntVar(&limit, "limit", 0, "最多显示的记录数，0 表示全部")
	} else {
		flags.StringVar(&date, "date", now.Format(time.DateOnly), "学习日期")
	}
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return usage, nil
		}
		return "", fmt.Errorf("%s 参数错误：%w，使用 studytime help 查看用法", command, err)
	}
	if command != "add" && flags.NArg() != 0 {
		return "", fmt.Errorf("%s 不接受额外参数 %q", command, flags.Arg(0))
	}
	topic = strings.TrimSpace(topic)
	if strings.IndexFunc(topic, unicode.IsControl) != -1 {
		return "", errors.New("学习主题不能包含控制字符")
	}
	dir, err := dataDir()
	if err != nil {
		return "", err
	}
	if command == "history" {
		return history(dir, from, to, topic, limit)
	}
	day, err := parseDate(date)
	if err != nil {
		return "", err
	}
	if command == "week" {
		return weekReport(dir, day, topic)
	}
	minutes, err := parseSessions(flags.Args())
	if err != nil {
		return "", err
	}
	if err := saveBatch(dir, batch{Date: date, Topic: topic, Minutes: minutes}, now); err != nil {
		return "", fmt.Errorf("保存学习记录失败：%w", err)
	}
	return fmt.Sprintf("已保存 %s 的 %d 条记录，合计 %s", date, len(minutes),
		formatDuration(summarize(minutes).totalMinutes)), nil
}

// 只在确定默认日期时读取本地时区，之后按日历日期计算，避免夏令时影响。
func parseDate(value string) (time.Time, error) {
	day, err := time.Parse(time.DateOnly, value)
	if err != nil || day.Year() < 1 {
		return time.Time{}, fmt.Errorf("日期 %q 无效，请使用 YYYY-MM-DD 格式", value)
	}
	return day, nil
}
