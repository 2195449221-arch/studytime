// Command studytime displays a weekly study total supplied in minutes.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func main() {
	minutes, err := parseMinutes(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("本周学习", formatDuration(minutes))
}

func parseMinutes(args []string) (int, error) {
	if len(args) != 1 {
		return 0, errors.New("用法：studytime <总分钟数>")
	}

	minutes, err := strconv.Atoi(args[0])
	if err != nil || minutes < 0 {
		return 0, errors.New("总分钟数必须是非负整数")
	}
	return minutes, nil
}
