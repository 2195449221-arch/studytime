# 第 1 课 · 改一次显示格式

**预计 30～45 分钟。** 你会亲自改一条测试、一个 Go 函数和一段文档，再做一次本地 Git 提交。

## 练习起始版本

本节练习基于提交 `0a5e858`。

如果当前代码已经包含完整的时长格式化功能，
可以在工作区干净的情况下创建一个独立的练习分支。

```bash
git switch -c practice/duration 0a5e858
```

完成练习后，可以切换回主分支继续学习。

## 需求

现在输入 `135`，用户看到的是「本周学习 135 分钟」。希望用户一眼看出学了几个小时。请保留「本周学习」这个前缀，把时长部分改成「2 小时 15 分钟」。

| 输入分钟数 | 函数应返回的完整字符串 | 为什么测它 |
| ---: | --- | --- |
| 0 | `0 小时 0 分钟` | 还没开始学习 |
| 59 | `0 小时 59 分钟` | 距离整小时差一分钟 |
| 60 | `1 小时 0 分钟` | 恰好跨过边界 |
| 61 | `1 小时 1 分钟` | 余数重新从 1 开始 |
| 135 | `2 小时 15 分钟` | 跨越多个小时 |

小时和分钟两个单位始终保留，数字不用补零。输入已经由 `parseMinutes` 校验。这次改动不涉及参数解析。

## 1. 确认起点

打开 PowerShell。下面的命令可以逐行执行。

```powershell
Set-Location -LiteralPath 'D:\Codex_project\全栈\studytime'
go version
git status -sb
go run . 135
go test ./...
```

首次练习应看到分支 `feat/duration`、输出「本周学习 135 分钟」和测试结果 `ok`。如果从主分支重新做一遍，请另外新建练习分支。若旧终端找不到 Go，重新打开终端，或在当前 PowerShell 临时执行 `$env:Path = "$HOME\sdk\go1.27.5\bin;$env:Path"`。

`go run .` 编译并运行当前目录的整个包。这里的 `main.go` 还会用到 `duration.go` 中的函数，单独运行 `go run main.go` 会漏掉它。

## 2. 跟踪一个数字

在 [main.go](../main.go) 里找到 `main` 函数。把输入 `135` 顺着这条路径读一遍。

| 位置 | 数据 | 发生了什么 |
| --- | --- | --- |
| `os.Args[1:]` | `[]string{"135"}` | 跳过程序名，留下用户输入的文本 |
| `parseMinutes` | `135, nil` | 得到整数和表示没有错误的 `nil` |
| `formatDuration` | `"135 分钟"` | 把整数转换为展示文本 |
| `fmt.Println` | 本周学习 135 分钟 | 加上前缀，输出并换行 |

打开 [duration.go](../duration.go)。今天先读懂这个函数。

```go
func formatDuration(minutes int) string {
	return fmt.Sprintf("%d 分钟", minutes)
}
```

- `package main` 表示该文件属于可执行程序的主包。`func main()` 是程序入口。
- `minutes int` 先写参数名，再写类型。对应 C++ 中的 `int minutes`。
- 括号后的 `string` 是返回类型。Go 用 `return` 交回结果。
- `fmt.Sprintf` 把值填入格式串，返回一个字符串。每个 `%d` 对应一个整数。打印由入口负责。

## 3. 先让测试告诉你哪里需要改

打开 [duration_test.go](../duration_test.go)，只把 `want := "135 分钟"` 改为 `want := "2 小时 15 分钟"`，保存。

```powershell
go test -run '^TestFormatDuration$' -v .
```

这次应该看到 `FAIL`，错误信息里会同时出现 `"135 分钟"` 和 `"2 小时 15 分钟"`。读懂它再继续。遇到 `build failed` 时，先按文件名和行号修正语法。

`got` 是函数实际返回的内容，`want` 是写在测试里的预期结果。在函数内部，`:=` 可以声明变量并由右侧推断类型。再次给已有变量赋值用 `=`。测试中的 `%q` 会给字符串加上引号，方便发现漏掉的空格。

## 4. 自己实现，再补边界测试

在 [duration.go](../duration.go) 中只改 `formatDuration` 的函数体。先想清楚给定分钟数可以分成几个完整小时，还剩多少分钟。试着自己写两个局部变量，给它们起能说明含义的名字。

下面的例子展示怎样在一个字符串里放入两个整数。只需阅读，无需放进项目。

```go
func formatProgress(solved, total int) string {
	remaining := total - solved
	return fmt.Sprintf("已完成 %d 道，还剩 %d 道", solved, remaining)
}
```

试着预测 `formatProgress(3, 10)` 的返回值。`solved, total int` 表示两个参数的类型都是 `int`。

<details>
<summary>卡住时再看算术提示</summary>

在 Go 中，`17 / 5` 得到整数 3，`17 % 5` 得到余数 2。两个整数相除会向零截断。处理非负数时，效果与 Python 的 `//` 相同。可以用 `const minutesPerHour = 60` 给换算关系起个名字。

</details>

再次运行第 3 步的测试。通过后，在 `duration_test.go` 增加一个名为 `TestFormatDurationExactHour` 的测试，自己写出输入为 60 的断言。继续覆盖表中的 0、59 和 61。可以参考 [main_test.go](../main_test.go) 中把多个输入放在一张表里循环检查的写法。

## 5. 交付这次改动

更新 [README](../README.md) 中的预期输出。逐条运行下面的命令，遇到错误先停下来修正。

```powershell
go fmt ./...
go test -count=1 -v ./...
go vet ./...
go run . 135
git diff
```

确认所有测试通过、`go vet` 没有报告问题、实际输出是「本周学习 2 小时 15 分钟」。检查差异后再提交。

```powershell
git add -- duration.go duration_test.go README.md
git diff --cached
git diff --cached --check
git commit -m "feat: 按小时和分钟展示学习时长"
git status -sb
git log -3 --oneline
```

最后的 `git status -sb` 应只显示分支名。保留这个分支供代码评审，提交只存在于本地。

**复盘题**　假如把函数里的 `fmt.Sprintf` 换成 `fmt.Printf` 并保留 `return`，编译器会接受吗？想一想调用者需要什么类型的返回值。
