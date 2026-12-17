// 本文件为补全练习：替换 TODO panic，保留公开签名。
package stage08_http

import (
	"encoding/json"
	"net/http"
)

type Profile struct {
	Name string `json:"name"`
}

var _ = json.NewEncoder

// 22：GET 时返回 200 和 JSON {"name":"gopher"}，Content-Type 为 application/json；其他方法返回 405。
func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	panic("TODO ProfileHandler")
}

// 23：读取 URL 查询参数 age，复用第 5 阶段 ParseAge；非法返回 400，合法返回 JSON {"age":数值}。自行补充包导入 asterion/learn/stage05_errors。无需限定请求方法。
func AgeHandler(w http.ResponseWriter, r *http.Request) {
	panic("TODO AgeHandler")
}

// 24：返回中间件；将请求头 X-Request-ID 回写到响应头，缺失时写 learning，然后恰好调用 next 一次。必须在 next 写正文前设置头。假设 next 非 nil。
func WithRequestID(next http.Handler) http.Handler {
	panic("TODO WithRequestID")
}
