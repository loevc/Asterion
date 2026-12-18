// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage02_collections

// 04：去重并保留首次出现的顺序；空输入返回长度为 0 的结果。不要修改输入。
func Unique(xs []int) []int {
	seen := make(map[int]bool)
	res := make([]int, 0)

	for i := range xs {
		if seen[xs[i]] {
			continue
		} else {
			seen[xs[i]] = true
			res = append(res, xs[i])
		}
	}
	return res
}

// 05：复制切片，使返回值与输入不共享底层数组；nil 输入返回 nil。
func Clone(xs []int) []int {
	if xs == nil {
		return nil
	}
	res := make([]int, 0)
	for i := range xs {
		res = append(res, xs[i])
	}
	return res
}

// 06：统计每个单词的次数，大小写敏感。即使输入 nil 也返回可写 map。
func Frequency(words []string) map[string]int {
	panic("TODO Frequency")
}
