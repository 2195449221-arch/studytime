package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
)

// 每次 add 写入一个批次。分钟数按用户输入的顺序保存，包含零和重复项。
type batch struct {
	Date    string `json:"date"`
	Topic   string `json:"topic,omitempty"`
	Minutes []int  `json:"minutes"`
}

func dataDir() (string, error) {
	if dir, ok := os.LookupEnv("STUDYTIME_DIR"); ok {
		if strings.TrimSpace(dir) == "" {
			return "", errors.New("STUDYTIME_DIR 不能为空")
		}
		return filepath.Abs(dir)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("无法定位用户目录，请设置 STUDYTIME_DIR：%w", err)
	}
	return filepath.Join(base, "studytime", "records"), nil
}

func saveBatch(dir string, b batch, now time.Time) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	// 先在同一目录写完整的临时文件。不同进程各写各的批次，无需重写历史。
	prefix := "studytime-" + now.UTC().Format("20060102T150405.000000000Z") + "-"
	file, err := os.CreateTemp(dir, prefix+"*.tmp")
	if err != nil {
		return err
	}
	tmp := file.Name()
	defer os.Remove(tmp)
	if err := json.NewEncoder(file).Encode(b); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, strings.TrimSuffix(tmp, ".tmp")+".json")
}

func readBatch(path string) (batch, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return batch{}, err
	}
	// 原样读取数字，避免手工编辑产生的 null 被静默转换成 0。
	var raw struct {
		Date    string            `json:"date"`
		Topic   string            `json:"topic"`
		Minutes []json.RawMessage `json:"minutes"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return batch{}, err
	}
	if _, err := parseDate(raw.Date); err != nil {
		return batch{}, err
	}
	if strings.IndexFunc(raw.Topic, unicode.IsControl) != -1 {
		return batch{}, errors.New("学习主题不能包含控制字符")
	}
	args := make([]string, len(raw.Minutes))
	for i, value := range raw.Minutes {
		args[i] = string(value)
	}
	minutes, err := parseSessions(args)
	return batch{Date: raw.Date, Topic: raw.Topic, Minutes: minutes}, err
}

func loadBatches(dir string) ([]batch, error) {
	// Windows 下 ReadDir 打开普通文件时可能返回“找不到路径”。
	// 先区分首次使用和目录配置错误，避免误报空历史。
	info, err := os.Stat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("检查记录目录失败：%w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("记录路径 %q 不是目录", dir)
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("读取记录目录失败：%w", err)
	}
	var batches []batch
	// ReadDir 按文件名排序，先读较新的批次，再按学习日期稳定排序。
	for _, file := range slices.Backward(files) {
		name := file.Name()
		if !file.Type().IsRegular() || !strings.HasPrefix(name, "studytime-") || !strings.HasSuffix(name, ".json") {
			continue
		}
		b, err := readBatch(filepath.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("无法读取 %s：%w", name, err)
		}
		batches = append(batches, b)
	}
	slices.SortStableFunc(batches, func(a, b batch) int {
		return strings.Compare(b.Date, a.Date)
	})
	return batches, nil
}
