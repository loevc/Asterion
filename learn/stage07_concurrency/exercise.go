// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage07_concurrency

import (
	"context"
	"sync"
)

var _ sync.Mutex

// 19：启动 workers 个 goroutine，每个把共享计数器加一 repeats 次。使用 Mutex 和 WaitGroup；任一参数 <= 0 返回 0。假设乘积不溢出。
func ParallelCount(workers, repeats int) int {
	panic("TODO ParallelCount")
}

// 20：用 select 向 out 发送 value，或在 ctx 取消时返回 ctx.Err()；不关闭 out。两者同时就绪允许任一结果，nil out 可被取消。
func Send(ctx context.Context, out chan<- int, value int) error {
	panic("TODO Send")
}

// 21：返回只读的无缓冲 channel。启动生产者依次发送 xs，结束或取消时关闭 channel。取消必须解除阻塞发送，不要每个元素创建 goroutine。调用者在消费结束前不得修改 xs。
func Stream(ctx context.Context, xs []int) <-chan int {
	panic("TODO Stream")
}
