# Java → Go：补全式学习路线

适合已经能独立开发 Java 服务的开发者。建议用 5～8 天完成，每天 60～90 分钟；时间充裕时可按阶段连续推进。练习只用标准库，与项目根目录的 Passkey 示例共用 `go.mod`，无需新增依赖。

## 怎么学

1. 在项目根目录打开终端，阅读下面的阶段说明和对应 `exercise.go`。
2. 把每个 `panic("TODO ...")` 替换为你的实现，可以补充 import、私有函数；保留公开签名和题目约定。
3. 运行该阶段测试，例如 `go test ./learn/stage01_basics -v`。单题可加 `-run '^TestClassify$'`。
4. 卡住先看 [提示](HINTS.md)，通过后再对照 [参考答案](SOLUTIONS.md)。不要只背实现，口头解释 Java 与 Go 的差异。
5. 全部完成后运行 `go test ./learn/... -count=1`；并发阶段额外执行 `go test -race ./learn/stage07_concurrency -count=1`。Windows 的 race 检查需要启用 CGO 和可用的 C 编译器。

**初始练习可以编译，但执行测试会因 TODO panic 失败，这是待完成题目的预期状态。** 因此，完成前在根目录运行 `go test ./...` 也会失败。只检查语法可运行 `go test ./learn/... -run '^$'`。不要删除测试或用固定答案绕过断言；可自行添加边界测试。

## 阶段与验收

| 阶段 | 文件 | 核心内容 / Java 迁移重点 | 完成标准 |
| --- | --- | --- | --- |
| 1，约 45 分钟 | [语法](stage01_basics/exercise.go) | 零值、显式转换、`:=`、`for`、`switch`、多返回值；无隐式数值拓宽 | 实现分类、累加、Unicode 字符计数，解释 byte 与 rune |
| 2，约 60 分钟 | [集合](stage02_collections/exercise.go) | 数组、slice、map；slice 不是 ArrayList，赋值不复制底层数组 | 去重保序、独立副本、词频，解释 nil map 的读写 |
| 3，约 45 分钟 | [函数](stage03_functions/exercise.go) | 函数值、变参、闭包、指针；Go 的参数始终按值传递 | 累加、计数器、原地修改，解释闭包捕获的状态 |
| 4，约 60 分钟 | [结构体与接口](stage04_interfaces/exercise.go) | struct、接收者、方法集、隐式接口、组合；没有 extends/implements | 余额修改、接口分派、typed nil，解释 `T` 与 `*T` 方法集 |
| 5，约 60 分钟 | [错误与资源](stage05_errors/exercise.go) | error、`%w`、`errors.Is`、defer、io.Reader；业务错误不靠异常 | 包装错误、关闭资源、defer 逆序，解释谁负责 Close |
| 6，约 45 分钟 | [泛型](stage06_generics/exercise.go) | 类型参数、约束、comparable；区别于 Java 类型擦除式使用习惯 | 泛型查找、映射、集合，解释 any 为什么不能直接用 == |
| 7，约 90 分钟 | [并发](stage07_concurrency/exercise.go) | goroutine、Mutex、WaitGroup、channel、select、context | 无丢失计数、可取消发送、正确关闭，race 检查通过 |
| 8，约 90 分钟 | [HTTP 与测试](stage08_http/exercise.go) | JSON tag、Handler、路由、中间件、httptest、表驱动测试 | 正确响应、参数校验、中间件；不启动真实端口也能测试 |

## Java 开发者先记住这些

- 包是组织与可见性的基本单位；大写名字可导出，小写名字只在包内可见。文件名不必与类型名相同。目录一般对应一个包，`main` 包的 `main()` 是程序入口。
- `var n int` 默认是 0；字符串是 `""`，布尔是 false，指针、slice、map、channel、接口的零值是 nil。局部变量用 `:=` 声明，已有变量用 `=` 赋值，注意内层作用域的 `err :=` 遮蔽。
- 数组 `[3]int` 长度属于类型且赋值复制元素；slice `[]int` 描述底层数组的一段。append 必须接收返回值，扩容可能换底层数组。map 无确定遍历顺序，并发写需要同步。
- Go 只有按值传递。传指针能修改其指向的对象；传 slice/map 的副本仍可能共享底层数据。`new(T)` 返回零值对象指针；`make` 用来初始化 slice、map、channel。
- struct 可以嵌入其他类型复用方法，但不是类继承。小接口通常由使用者定义；不必为每个结构体制造一个接口。
- `error` 是普通接口值。预期失败返回 error；panic/recover 用于异常情形，不替代业务错误处理。`defer` 在函数返回时执行，不是在代码块结束时执行。
- goroutine 不是 Java Thread 的一对一替代；启动后必须考虑结束、等待、取消。context 通常作为第一个参数显式传递，不用来装业务参数。
- `go.mod` 定义模块路径和依赖；`go.sum` 记录校验信息。本项目已存在 vendor。练习无需执行 `go get` 或修改现有依赖。

## 工程工具小练习

完成后执行 `gofmt -w learn`、`go vet ./learn/...`，阅读测试中的 `t.Run`、`t.Cleanup`、`httptest.NewRecorder`。尝试给任意纯函数添加 `BenchmarkXxx(b *testing.B)`，运行 `go test ./learn/stage01_basics -bench . -run '^$'`。再为字符串处理添加一个 `FuzzXxx(f *testing.F)`，学习用不变量而非固定输出验证代码。

## 毕业任务：回到当前项目

读 [main.go](../main.go)，先不修改认证逻辑，回答并用代码位置说明：

1. `*demoUser` 为什么满足外部库的 User 接口？若改成值接收者会有什么影响？
2. `pending := d.pending` 复制了什么？其中如果包含 slice，会深拷贝吗？
3. `defer d.mu.Unlock()` 覆盖哪些提前返回？锁内调用库函数的代价是什么？
4. 为什么读 Cookie 失败时不会访问 `cookie.Value`？为什么 `WriteHeader` 必须早于正文？
5. `//go:embed`、空白导入和 `any` 分别解决什么问题？
6. 尝试为无需真实认证器的路由编写 httptest：错误 Origin、未知 kind、缺少 Cookie。不要把练习中的简化 HTTP 接口作为生产认证逻辑。

拓展顺序：标准库文件与网络 IO → `database/sql` 的连接池、事务和 context → 集成测试与基准测试 → pprof 性能分析。先完成这 24 道核心题，再进入框架和数据库。
