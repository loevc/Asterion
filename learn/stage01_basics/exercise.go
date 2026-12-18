// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage01_basics

// 01：用 switch 将负数、零、正数分别分类为 negative、zero、positive。
func Classify(n int) string {
	switch {
	case n > 0:
		return "positive"
	case n == 0:
		return "zero"
	case n < 0:
		return "negative"
	}
	return "error"
	//panic("TODO Classify")
}

// 02：用 for 累加 1..n；n <= 0 返回 0。假设结果不溢出 int。
func SumTo(n int) int {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	return sum
}

// 03：返回 UTF-8 字节数与 rune 数。用 range 统计后者。
func TextSize(s string) (bytes int, runes int) {
	bytes = len(s)
	runes = len([]rune(s))
	return bytes, runes
}
