# 分级提示与复盘

先看方向提示；仍然卡住，再看对应语法。每一阶段完成后回答复盘问题。

## 1. 基本语法

- 01 Classify：Go 的 switch 可以没有表达式。写 `switch { case n < 0: ... }`，分支默认不会穿透，不用 break。
- 02 SumTo：只有 for，没有 while。经典循环仍写作 `for i := 1; i <= n; i++`；Go 不允许把 `i++` 当表达式使用。
- 03 TextSize：`len(s)` 是字节长度；`for range s` 按 UTF-8 解码迭代 rune。rune 是 int32 的别名。rune 数不一定等于人眼看到的字形数量，例如组合音标和组合 emoji。

复盘：`var n int` 与 `n := 0` 分别能出现在哪里？`int64(n)` 为什么需要显式转换？为什么不能用 `len("你好")` 表示字符数？

## 2. 集合与共享

- 04 Unique：用 map 记住是否见过，用另一条 slice 保存输出。不能最后遍历 map 生成结果，否则无法保证顺序。
- 05 Clone：`out := xs` 只复制 slice 描述信息；用 `make([]int, len(xs))` 配合 `copy`。别忘了 nil 分支。
- 06 Frequency：`make(map[string]int)` 初始化后才能写入；读取不存在的键返回 int 的零值，所以可以直接递增。

复盘：对 slice 元素赋值会影响调用者吗？在被调函数里 append 后，调用者的 slice 长度会改变吗？`v, ok := m[key]` 如何区分不存在与值为 0？在纸上画出两个 slice 共享数组的情况。

## 3. 函数、闭包、指针

- 07 Sum：`...int` 在函数体内就是 `[]int`；传已有切片时写 `Sum(xs...)`。
- 08 NewCounter：返回 `func() int { ... }`，引用外层 start。这个闭包未提供并发安全保证。
- 09 Increment：`n` 是指针，`*n` 是指向的值。nil 检查应在解引用之前。Go 不支持一般指针算术。

复盘：为什么传 `int` 无法修改调用者变量，传 `*int` 可以？指针本身是不是也被复制了？闭包状态为什么不会在外层函数返回时失效？

## 4. struct 与接口

- 10 Deposit：接收者用 `*Account`，先校验再修改。现成的 fmt 包可以生成错误。Wallet 嵌入 Account，方法可被提升，但 Wallet 不是 Account 的子类。
- 11 Greet：只依赖 `Named.Name()`，不要判断具体实现是否为 User。测试里的 robot 也能直接实现接口，不需要显式声明 implements。
- 12 OptionalName：接口可以理解为“动态类型 + 动态值”。装入 `(*User)(nil)` 后动态类型不为空，因此接口不等于 nil。必须在装入接口之前判断 u。

复盘：`var _ Named = (*User)(nil)` 检查什么？改成 `var _ Named = User{}` 为什么不成立？虽然可寻址变量常能自动取地址调用指针方法，但接口赋值不会这样补全方法集。

## 5. error、defer 与资源

- 13 ParseAge：`strconv.Atoi` 返回值和错误；`fmt.Errorf("...: %w", ErrInvalidAge)` 包装错误。`%v` 只格式化，不保留供 errors.Is 解包的关系。
- 14 ReadAndClose：命名返回值可以在 defer 中修改。先注册关闭，再读取；仅在当前 err 为 nil 时用关闭错误覆盖它。io.ReadAll 可能同时返回部分数据和错误。资源所有权在本题注释中明确约定，不应随意关闭调用者仍要使用的资源。
- 15 DeferOrder：defer 后进先出。需要闭包在返回前追加到命名返回 slice；不要直接注册一个已经求值的 append 表达式。

复盘：`defer f(x)` 的参数何时求值，与 `defer func(){ f(x) }()` 有何不同？`errors.Is` 和 `errors.As` 分别用于判断错误链中的目标错误和提取指定类型？如果读取失败又关闭失败，本题为什么优先保留读取错误？

## 6. 泛型

- 16 Index：`[T comparable]` 允许 ==；string、int 和字段都可比较的 struct 都能用。slice、map、func 不能直接作为这种比较的操作数。
- 17 Map：类型参数 T、R 可以不同。先按输入长度分配 `[]R`，用索引填充；函数参数本身也有静态类型。
- 18 Set：map 的键必须可比较，值用 `struct{}{}` 表示不需要额外的业务值；存在性通过第二返回值判断。

复盘：为什么 Map 使用 any 就够了，Index 却不行？给 Index 传入 `[]any` 时，若动态值包含 slice，比较仍可能 panic；静态约束不意味着所有接口动态值都安全。什么时候普通函数或小接口比泛型更清晰？

## 7. 并发与取消

- 19 ParallelCount：在启动 goroutine **之前**调用 wg.Add；每个 goroutine defer wg.Done。计数器的读改写放在同一临界区；Wait 返回后才返回结果。不要复制正在使用的 Mutex。
- 20 Send：`select { case out <- value: ...; case <-ctx.Done(): ... }`。nil channel 的通信会阻塞，但 select 的其他分支仍可被选择。取消不是优先级：多个 case 同时就绪时不保证选择取消。
- 21 Stream：由生产者创建并关闭 channel；用 defer close(out) 覆盖所有退出路径。复用 Send，让没有消费者时也能响应取消。消费者若提前退出，需要 cancel，不能只丢弃 channel。

复盘：接收关闭 channel 后会发生什么？`value, ok := <-ch` 如何判断结束？谁该 close，为什么向已关闭 channel 发送会 panic？无缓冲 channel 的发送什么时候才完成？goroutine 调度顺序可以作为测试断言吗？

本阶段测试使用截止时间避免永久等待，正式运行也可加 `-timeout 15s`。通过测试不代表所有并发错误都已排除：race 检测只覆盖本次运行实际执行到的路径。测试不会证明你确实用了 goroutine，需要对照题目自行检查实现。

## 8. HTTP、JSON 与测试

- 22 ProfileHandler：先检查方法，再设置头，最后 json.NewEncoder(w).Encode。首次写正文会隐式写入 200；后补 Header 通常太迟。JSON 只编码导出字段，tag 控制 JSON 字段名。
- 23 AgeHandler：添加 `"asterion/learn/stage05_errors"` 导入；调用 `stage05_errors.ParseAge(...)`。这是模块内包复用，所以应先完成阶段 5。失败后写 400 并 return。
- 24 WithRequestID：返回 http.HandlerFunc 适配的闭包，设置头之后调用 next.ServeHTTP。不要新建真实服务器来做单元测试。

复盘：httptest.NewRequest、NewRecorder 分别代替什么？为何中间件测试用 `w.Result().Header` 检查已发送的头，而不是仅查看可变 Header map？注册路由时 `http.NewServeMux().HandleFunc` 接受什么？

这里 JSON 编码的值结构固定，参考解为了突出题目省略了响应写入错误的日志处理。生产服务还需要请求体大小限制、输入校验、超时、取消传播与错误日志；响应已经开始后不能简单再写一次 500。Request ID 题只练习中间件，生产中应校验来自客户端的标识。
