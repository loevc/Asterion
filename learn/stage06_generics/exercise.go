// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage06_generics

// 16：返回目标第一次出现的索引；找不到返回 -1。想一想约束为何是 comparable。
func Index[T comparable](xs []T, target T) int {
	panic("TODO Index")
}

// 17：将每个元素经 f 转换，保序，不修改输入；空输入得到空结果。假设 f 非 nil。
func Map[T, R any](xs []T, f func(T) R) []R {
	panic("TODO Map")
}

// 18：以 map[T]struct{} 创建去重集合；nil 输入也返回可写集合。
func Set[T comparable](xs []T) map[T]struct{} {
	panic("TODO Set")
}
