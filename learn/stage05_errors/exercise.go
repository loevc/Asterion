// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage05_errors

import (
	"errors"
	"fmt"
	"io"
	"strconv"
)

var ErrInvalidAge = errors.New("invalid age")
var _ = fmt.Errorf
var _ = strconv.Atoi

// 13：十进制年龄须在 0..150；解析失败或越界时返回 0 和包含原输入、包装 ErrInvalidAge 的错误。
func ParseAge(raw string) (int, error) {
	panic("TODO ParseAge")
}

// 14：本函数拥有 r（非 nil），读取全部内容并始终 Close 一次。读取失败优先返回读取错误，否则返回关闭错误；保留已读字节。用 defer，不能吞掉错误。
func ReadAndClose(r io.ReadCloser) (data []byte, err error) {
	panic("TODO ReadAndClose")
}

// 15：用两个 defer 先注册追加 1、再注册追加 2；正常路径追加 0。返回 [0,2,1]，不允许直接构造结果常量。
func DeferOrder() (order []int) {
	panic("TODO DeferOrder")
}
