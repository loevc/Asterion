// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage04_interfaces

import (
	"fmt"
)

type Account struct{ Balance int }
type Named interface{ Name() string }
type User struct{ Label string }

func (u *User) Name() string { return u.Label }

// 编译期检查：*User 的方法集实现 Named。
var _ Named = (*User)(nil)

// 嵌入是组合，Account 的方法会提升到 Wallet。
type Wallet struct{ Account }

var _ = fmt.Errorf

// 10：使用指针接收者增加余额。金额 <= 0 时返回错误且不修改余额。假设接收者非 nil 且不溢出。
func (a *Account) Deposit(amount int) error {
	panic("TODO Deposit")
}

// 11：通过接口返回 "hello, " 加名字；真正的 nil 接口返回 "anonymous"。本题不传 typed nil。
func Greet(n Named) string {
	panic("TODO Greet")
}

// 12：u 为 nil 时返回真正的 nil 接口；否则返回 u。先预测直接 return u 会发生什么。
func OptionalName(u *User) Named {
	panic("TODO OptionalName")
}
