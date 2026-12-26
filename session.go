package main

type studyStats struct {
	count          int
	totalMinutes   int
	longestMinutes int
}

func summarize(sessions []int) studyStats {
	max := 0
	count := len(sessions)
	total := 0
	for _, minutes := range sessions {
		total += minutes
		if minutes > max {
			max = minutes
		}
	}
	return studyStats{count: count, totalMinutes: total, longestMinutes: max}
}
