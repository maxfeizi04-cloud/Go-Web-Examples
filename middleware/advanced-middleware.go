// 声明主包，Go 程序的入口
package main

// 导入所需的包
import (
	"fmt"      // 用于格式化输出
	"log"      // 用于日志输出
	"net/http" // 提供 HTTP 服务端实现
	"time"     // 用于计算请求耗时
)

// ============================================================
// 定义 Middleware 类型
// 本质上是一个函数类型：接收一个 HandlerFunc，返回一个新的 HandlerFunc
// 这是中间件的统一签名，所有中间件都遵循这个格式
// ============================================================

type Middleware func(http.HandlerFunc) http.HandlerFunc

// ============================================================
// logger 中间件工厂函数
// 没有参数，返回一个 Middleware
// 作用：记录每个请求的 URL 路径和处理耗时
// ============================================================
func logger() Middleware {
	// 返回一个 Middleware（符合 Middleware 类型的函数）
	return func(f http.HandlerFunc) http.HandlerFunc {
		// 返回一个被包装后的新 HandlerFunc
		return func(w http.ResponseWriter, r *http.Request) {
			// 记录请求开始时间
			start := time.Now()

			// defer：在函数返回前执行（即请求处理完成后）
			// 打印请求路径和耗时
			// 例如：2024/xx/xx / 1.234ms
			defer func() {
				log.Println(r.URL.Path, time.Since(start))
			}()

			// 调用原始处理函数（或下一个中间件）
			f(w, r)
		}
	}
}

// ============================================================
// Method 中间件工厂函数
// 参数：m string → 允许的 HTTP 方法（如 "GET"、"POST"）
// 作用：限制请求只允许指定的 HTTP 方法
// ============================================================

func Method(m string) Middleware {
	// 返回一个 Middleware
	return func(f http.HandlerFunc) http.HandlerFunc {
		// 返回一个被包装后的新 HandlerFunc
		return func(w http.ResponseWriter, r *http.Request) {
			// 检查请求方法是否与允许的方法不匹配
			if r.Method != m {
				// 方法不匹配，返回 400 Bad Request
				// http.StatusText(http.StatusBadRequest) → "Bad Request"
				http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
				return // 不继续执行后续处理
			}
			// 方法匹配，继续执行原始处理函数
			f(w, r)
		}
	}
}

// ============================================================
// Chain 链式调用函数
// 参数：
//   f http.HandlerFunc    → 最终要执行的业务处理函数
//   middlewares ...Middleware → 可变参数，传入多个中间件
// 返回值：http.HandlerFunc → 包装后的完整处理函数
//
// 核心逻辑：从左到右依次用中间件包装函数 f
// ============================================================

func Chain(f http.HandlerFunc, middlewares ...Middleware) http.HandlerFunc {
	// 遍历所有中间件
	for _, m := range middlewares {
		// 每次用当前中间件包装 f，结果赋值回 f
		// f = m(f) 等价于：把 f 传入中间件 m，返回新的包装函数，再赋给 f
		f = m(f)
	}
	// 返回最终包装完成的函数
	return f
}

// Hello 是业务处理函数，向响应中写入 "Hello World"
func Hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello World")
}

// main 函数，程序的入口点
func main() {
	// Chain(Hello, Method("GET"), logger()) 的执行过程：
	//
	// 第一步：f = Method("GET")(Hello)
	//         → 包装后：先检查是否为 GET 请求，是则执行 Hello
	//
	// 第二步：f = logger()(上一步的结果)
	//         → 包装后：先记录日志和耗时，再执行上一步的结果
	//
	// 最终结构（从外到内）：
	//   logger → Method("GET") → Hello
	//
	http.HandleFunc("/", Chain(Hello, Method("GET"), logger()))

	// 启动服务器，监听 8080 端口
	http.ListenAndServe(":8080", nil)
}
