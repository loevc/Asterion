# 参考答案

先完成练习再看这里。以下为每阶段完整实现，可与对应 exercise.go 对照；测试文件无需修改。答案不是唯一写法。

## stage01_basics

```go
// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage01_basics

// 01：用 switch 将负数、零、正数分别分类为 negative、zero、positive。
func Classify(n int) string {
	switch {
	case n < 0:
		return "negative"
	case n == 0:
		return "zero"
	default:
		return "positive"
	}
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
	for range s {
		runes++
	}
	return
}
```

## stage02_collections

```go
// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage02_collections

// 04：去重并保留首次出现的顺序；空输入返回长度为 0 的结果。不要修改输入。
func Unique(xs []int) []int {
	seen := make(map[int]bool)
	var out []int
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

// 05：复制切片，使返回值与输入不共享底层数组；nil 输入返回 nil。
func Clone(xs []int) []int {
	if xs == nil {
		return nil
	}
	out := make([]int, len(xs))
	copy(out, xs)
	return out
}

// 06：统计每个单词的次数，大小写敏感。即使输入 nil 也返回可写 map。
func Frequency(words []string) map[string]int {
	counts := make(map[string]int)
	for _, word := range words {
		counts[word]++
	}
	return counts
}
```

## stage03_functions

```go
// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage03_functions

// 07：补全变参累加；无参数返回 0。
func Sum(values ...int) int {
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}

// 08：返回闭包，每次调用先加一再返回；不同计数器的状态相互独立。
func NewCounter(start int) func() int {
	return func() int { start++; return start }
}

// 09：通过指针使原值加一；nil 指针不做任何操作。
func Increment(n *int) {
	if n != nil {
		*n = *n + 1
	}
}
```

## stage04_interfaces

```go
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

// 10：使用指针接收者增加余额。金额 <= 0 时返回错误且不修改余额。假设接收者非 nil 且不溢出。
func (a *Account) Deposit(amount int) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be positive: %d", amount)
	}
	a.Balance += amount
	return nil
}

// 11：通过接口返回 "hello, " 加名字；真正的 nil 接口返回 "anonymous"。本题不传 typed nil。
func Greet(n Named) string {
	if n == nil {
		return "anonymous"
	}
	return "hello, " + n.Name()
}

// 12：u 为 nil 时返回真正的 nil 接口；否则返回 u。先预测直接 return u 会发生什么。
func OptionalName(u *User) Named {
	if u == nil {
		return nil
	}
	return u
}
```

## stage05_errors

```go
// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage05_errors

import (
	"errors"
	"fmt"
	"io"
	"strconv"
)

var ErrInvalidAge = errors.New("invalid age")

// 13：十进制年龄须在 0..150；解析失败或越界时返回 0 和包含原输入、包装 ErrInvalidAge 的错误。
func ParseAge(raw string) (int, error) {
	age, err := strconv.Atoi(raw)
	if err != nil || age < 0 || age > 150 {
		return 0, fmt.Errorf("age %q: %w", raw, ErrInvalidAge)
	}
	return age, nil
}

// 14：本函数拥有 r（非 nil），读取全部内容并始终 Close 一次。读取失败优先返回读取错误，否则返回关闭错误；保留已读字节。用 defer，不能吞掉错误。
func ReadAndClose(r io.ReadCloser) (data []byte, err error) {
	defer func() {
		closeErr := r.Close()
		if err == nil {
			err = closeErr
		}
	}()
	return io.ReadAll(r)
}

// 15：用两个 defer 先注册追加 1、再注册追加 2；正常路径追加 0。返回 [0,2,1]，不允许直接构造结果常量。
func DeferOrder() (order []int) {
	defer func() { order = append(order, 1) }()
	defer func() { order = append(order, 2) }()
	order = append(order, 0)
	return
}
```

## stage06_generics

```go
// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage06_generics

// 16：返回目标第一次出现的索引；找不到返回 -1。想一想约束为何是 comparable。
func Index[T comparable](xs []T, target T) int {
	for i, x := range xs {
		if x == target {
			return i
		}
	}
	return -1
}

// 17：将每个元素经 f 转换，保序，不修改输入；空输入得到空结果。假设 f 非 nil。
func Map[T, R any](xs []T, f func(T) R) []R {
	out := make([]R, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

// 18：以 map[T]struct{} 创建去重集合；nil 输入也返回可写集合。
func Set[T comparable](xs []T) map[T]struct{} {
	out := make(map[T]struct{})
	for _, x := range xs {
		out[x] = struct{}{}
	}
	return out
}
```

## stage07_concurrency

```go
// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage07_concurrency

import (
	"context"
	"sync"
)

// 19：启动 workers 个 goroutine，每个把共享计数器加一 repeats 次。使用 Mutex 和 WaitGroup；任一参数 <= 0 返回 0。假设乘积不溢出。
func ParallelCount(workers, repeats int) int {
	if workers <= 0 || repeats <= 0 {
		return 0
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	count := 0
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < repeats; j++ {
				mu.Lock()
				count++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return count
}

// 20：用 select 向 out 发送 value，或在 ctx 取消时返回 ctx.Err()；不关闭 out。两者同时就绪允许任一结果，nil out 可被取消。
func Send(ctx context.Context, out chan<- int, value int) error {
	select {
	case out <- value:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// 21：返回只读的无缓冲 channel。启动生产者依次发送 xs，结束或取消时关闭 channel。取消必须解除阻塞发送，不要每个元素创建 goroutine。调用者在消费结束前不得修改 xs。
func Stream(ctx context.Context, xs []int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, x := range xs {
			if err := Send(ctx, out, x); err != nil {
				return
			}
		}
	}()
	return out
}
```

## stage08_http

```go
// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage08_http

import (
	"asterion/learn/stage05_errors"
	"encoding/json"
	"net/http"
)

type Profile struct {
	Name string `json:"name"`
}

// 22：GET 时返回 200 和 JSON {"name":"gopher"}，Content-Type 为 application/json；其他方法返回 405。
func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Profile{Name: "gopher"})
}

// 23：读取 URL 查询参数 age，复用第 5 阶段 ParseAge；非法返回 400，合法返回 JSON {"age":数值}。自行补充包导入 asterion/learn/stage05_errors。无需限定请求方法。
func AgeHandler(w http.ResponseWriter, r *http.Request) {
	age, err := stage05_errors.ParseAge(r.URL.Query().Get("age"))
	if err != nil {
		http.Error(w, "invalid age", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"age": age})
}

// 24：返回中间件；将请求头 X-Request-ID 回写到响应头，缺失时写 learning，然后恰好调用 next 一次。必须在 next 写正文前设置头。假设 next 非 nil。
func WithRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = "learning"
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r)
	})
}
```
