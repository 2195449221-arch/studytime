package main

import "fmt"

// formatDuration 将已校验的非负分钟数转换为展示文本。
func formatDuration(minutes int) string {
	hours := minutes / 60
	remainingMinutes := minutes % 60
	return fmt.Sprintf("%d 小时 %d 分钟", hours, remainingMinutes)
}
