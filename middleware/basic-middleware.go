// 声明主包，Go 程序的入口
package main

// 导入所需的包
import (
	"fmt"      // 用于格式化输出，向响应中写入内容
	"log"      // 用于日志输出
	"net/http" // 提供 HTTP 客户端和服务端的实现
)

// ============================================================
// logger 是一个中间件函数
// 参数：f http.HandlerFunc → 传入被包装的原始处理函数
// 返回值：http.HandlerFunc → 返回一个新的处理函数（包含日志功能）
//
// 本质：接收一个函数，返回一个增强后的函数
// ============================================================
func logger1(f http.HandlerFunc) http.HandlerFunc {
	// 返回一个新的处理函数
	// 这个新函数在执行原始函数 f 之前，先记录请求路径
	return func(w http.ResponseWriter, r *http.Request) {
		// 打印请求的 URL 路径到日志
		// 例如访问 /foo，日志输出：2024/xx/xx /foo
		log.Println(r.URL.Path)

		// 调用原始的处理函数 f，继续正常的业务逻辑
		// 这一步保证了被包装的函数仍然正常执行
		f(w, r)
	}
}

// foo 是一个普通的处理函数，处理 /foo 路径的请求
func foo(w http.ResponseWriter, r *http.Request) {
	// 向响应体中写入字符串 "foo"
	fmt.Fprintln(w, "foo")
}

// bar 是一个普通的处理函数，处理 /bar 路径的请求
func bar(w http.ResponseWriter, r *http.Request) {
	// 向响应体中写入字符串 "bar"
	fmt.Fprintln(w, "bar")
}

// main 函数，程序的入口点
func main() {
	// 注册路由 "/foo"
	// logger(foo) 的含义：
	//   1. 将 foo 函数传入 logger
	//   2. logger 返回一个新函数（先打印日志，再执行 foo）
	//   3. 将这个新函数注册为 "/foo" 的处理函数
	http.HandleFunc("/foo", logger1(foo))

	// 注册路由 "/bar"，同理，也被 logger 包装
	http.HandleFunc("/bar", logger1(bar))

	// 启动 HTTP 服务器，监听 8080 端口
	http.ListenAndServe(":8080", nil)
}
