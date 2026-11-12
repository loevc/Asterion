package main

import (
	"crypto/rand"
	// _ 只导入包，不在当前文件绑定包名。使用 go:embed 指令时需要导入 embed。
	_ "embed"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// 编译器把 index.html 的内容嵌入下方的字节切片，运行时可直接写入 HTTP 响应。
//
//go:embed index.html
var page []byte

const origin = "http://localhost:8080"

// struct 把相关字段放在一起。[]T 是元素类型为 T 的切片，初始值 nil 的长度为 0。
type demoUser struct {
	id          []byte
	credentials []webauthn.Credential
}

// (u *demoUser) 是指针接收者。这四个方法的签名使 *demoUser 自动满足库的 User 接口。
func (u *demoUser) WebAuthnID() []byte                         { return u.id }
func (u *demoUser) WebAuthnName() string                       { return "demo" }
func (u *demoUser) WebAuthnDisplayName() string                { return "Asterion Demo" }
func (u *demoUser) WebAuthnCredentials() []webauthn.Credential { return u.credentials }

// ceremony 保存一次注册或登录的临时状态。token 通过 Cookie 往返，session 包含库生成的 challenge。
type ceremony struct {
	token   string
	kind    string
	expires time.Time
	session webauthn.SessionData
}

// demo 是所有请求共享的应用对象。mu 保护会被并发访问的 user 和 pending。
type demo struct {
	mu      sync.Mutex
	auth    *webauthn.WebAuthn
	user    demoUser
	pending ceremony
}

func main() {
	// := 声明变量并推断类型。& 取结构体的地址，New 同时返回实例和错误。
	auth, err := webauthn.New(&webauthn.Config{
		RPDisplayName: "Asterion",
		// RPID 是 WebAuthn 的站点标识。RPOrigins 则包含协议、主机和端口。
		RPID:      "localhost",
		RPOrigins: []string{origin},
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			// 注册时要求平台认证器、可发现凭证，并要求用户在设备上完成验证。
			AuthenticatorAttachment: protocol.Platform,
			ResidentKey:             protocol.ResidentKeyRequirementRequired,
			UserVerification:        protocol.VerificationRequired,
		},
	})
	// Go 通常显式检查 error。初始化失败时，log.Fatal 打印错误并退出进程。
	if err != nil {
		log.Fatal(err)
	}

	// 按字段名初始化 demo。[]byte(...) 将字符串转换为字节切片，未指定的字段取零值。
	app := &demo{auth: auth, user: demoUser{id: []byte(rand.Text())}}
	mux := http.NewServeMux()
	// 匿名函数直接作为路由处理器。{$} 表示路径在这里结束，只匹配根路径。
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	// app.begin 和 app.finish 是绑定到同一个 app 的方法值，收到请求时由路由器调用。
	mux.HandleFunc("POST /{kind}/begin", app.begin)
	mux.HandleFunc("POST /{kind}/finish", app.finish)

	// 只监听本机。读写超时作用于单次 HTTP 请求，设备验证发生在两次请求之间。
	server := &http.Server{
		Addr:         "127.0.0.1:8080",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		Handler:      mux,
	}
	log.Printf("Open %s", origin)
	log.Fatal(server.ListenAndServe())
}

// begin 生成浏览器需要的选项，并保存 finish 所需的校验状态。
func (d *demo) begin(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != origin {
		// http.Error 写出响应，return 负责结束当前函数。
		http.Error(w, "Invalid origin", http.StatusForbidden)
		return
	}
	// 先加锁再安排解锁。defer 会在函数返回时执行，提前 return 也会解锁。
	d.mu.Lock()
	defer d.mu.Unlock()

	// PathValue 读取路由中的 {kind}。
	kind := r.PathValue("kind")
	// 注册和登录的选项类型不同，用 any 保存，最后统一编码为 JSON。
	var options any
	var session *webauthn.SessionData
	var err error
	// 变量在 switch 外声明，分支用 = 赋值，之后可以统一处理错误。
	switch kind {
	case "register":
		if len(d.user.credentials) != 0 {
			http.Error(w, "This demo already has a Passkey", http.StatusConflict)
			return
		}
		// &d.user 传入用户的地址，使库能调用 *demoUser 上定义的接口方法。
		options, session, err = d.auth.BeginRegistration(&d.user)
	case "login":
		if len(d.user.credentials) == 0 {
			http.Error(w, "Register a Passkey first", http.StatusConflict)
			return
		}
		options, session, err = d.auth.BeginLogin(&d.user, webauthn.WithUserVerification(protocol.VerificationRequired))
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("%s begin: %v", kind, err)
		http.Error(w, "Could not start verification", http.StatusInternalServerError)
		return
	}

	// 这里只保存一次待完成的操作，新的 begin 会覆盖旧状态。
	// *session 取出指针指向的值。此处按字段声明顺序初始化结构体。
	d.pending = ceremony{rand.Text(), kind, time.Now().Add(2 * time.Minute), *session}
	// 浏览器在后续请求中带回 Cookie 令牌，服务端用它匹配这次操作。
	http.SetCookie(w, &http.Cookie{
		Name: "asterion_ceremony", Value: d.pending.token, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 120,
	})
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	// Encoder 直接把 JSON 写到 w。响应头要在写入正文前设置。
	json.NewEncoder(w).Encode(options)
}

// finish 取出一次性状态，并让 WebAuthn 库验证浏览器的响应。
func (d *demo) finish(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != origin {
		http.Error(w, "Invalid origin", http.StatusForbidden)
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	kind := r.PathValue("kind")
	cookie, err := r.Cookie("asterion_ceremony")
	// 先把结构体赋给局部变量，之后清空 d.pending 时仍可使用这份状态。
	pending := d.pending
	// || 从左向右短路求值。读取 Cookie 失败时，会跳过 cookie.Value。
	if err != nil || cookie.Value != pending.token || kind != pending.kind || !time.Now().Before(pending.expires) {
		http.Error(w, "Verification expired or missing. Please try again.", http.StatusBadRequest)
		return
	}
	// 用零值结构体清空共享状态。验证失败也需要重新开始。
	d.pending = ceremony{}
	// 64<<10 等于 64×1024，限制请求正文最多读取 64 KiB。
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)

	var credential *webauthn.Credential
	switch kind {
	case "register":
		// 验证注册响应并取得新凭证，包括凭证 ID 和公钥。
		credential, err = d.auth.FinishRegistration(&d.user, pending.session, r)
	case "login":
		// 用已有公钥验签，同时校验 challenge、网站来源和用户验证等条件。
		credential, err = d.auth.FinishLogin(&d.user, pending.session, r)
	}
	if err != nil {
		log.Printf("%s finish: %v", kind, err)
		http.Error(w, "Passkey verification failed", http.StatusBadRequest)
		return
	}

	// 解引用 credential，构造单元素切片。登录成功后也保存库返回的更新记录。
	d.user.credentials = []webauthn.Credential{*credential}
	// 204 表示本次验证成功，响应没有正文。
	w.WriteHeader(http.StatusNoContent)
}
