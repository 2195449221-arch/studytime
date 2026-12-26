package main

type studyStats struct {
	count          int
	totalMinutes   int
	longestMinutes int
}

// summarize 的输入已经过校验，分钟数非负且总和不超过 int 上限。
func summarize(sessions []int) studyStats {
	longest := 0
	count := len(sessions)
	total := 0
	for _, minutes := range sessions {
		total += minutes
		if minutes > longest {
			longest = minutes
		}
	}
	return studyStats{count: count, totalMinutes: total, longestMinutes: longest}
}
