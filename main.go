// Command studytime displays a weekly study total supplied in minutes.
package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	output, err := run(os.Args[1:], time.Now())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(output)
}

func quickReport(args []string) (string, error) {
	sessions, err := parseSessions(args)
	if err != nil {
		return "", err
	}
	stats := summarize(sessions)
	if stats.count == 1 {
		return "本周学习 " + formatDuration(stats.totalMinutes), nil
	}
	return "本周学习统计\n" + formatStats(stats), nil
}
