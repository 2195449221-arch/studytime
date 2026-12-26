package main

import "fmt"

// formatDuration 将已校验的非负分钟数转换为展示文本。
func formatDuration(minutes int) string {
	return fmt.Sprintf("%d 分钟", minutes)
}
