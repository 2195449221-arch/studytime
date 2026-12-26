package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

// parseSessions 整批校验，非法参数不会留下部分结果。
func parseSessions(args []string) ([]int, error) {
	if len(args) == 0 {
		return nil, errors.New("请至少输入一次学习的分钟数")
	}
	sessions := make([]int, 0, len(args))
	total := 0
	for i, raw := range args {
		n, err := strconv.Atoi(raw)
		if errors.Is(err, strconv.ErrRange) {
			return nil, fmt.Errorf("第 %d 个参数 %q 超出 int 范围", i+1, raw)
		}
		if err != nil {
			return nil, fmt.Errorf("第 %d 个参数 %q 无效，请输入十进制整数分钟数", i+1, raw)
		}
		if n < 0 {
			return nil, fmt.Errorf("第 %d 个参数 %q 不能是负数", i+1, raw)
		}
		if n > math.MaxInt-total {
			return nil, fmt.Errorf("第 %d 个参数导致累计分钟数超出 int 范围", i+1)
		}
		total += n
		sessions = append(sessions, n)
	}
	return sessions, nil
}
