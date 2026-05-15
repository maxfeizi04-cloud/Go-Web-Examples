// 声明主包，Go 程序的入口
package main

// 导入所需的包
import (
	"html/template" // 提供 HTML 模板引擎，用于生成动态 HTML 页面
	"net/http"      // 提供 HTTP 客户端和服务端的实现
)

// 定义结构体 ContactDetails，用于存储表单提交的数据
// 每个字段对应表单中的一个输入项
type ContactDetails struct {
	Email   string // 邮箱地址
	Subject string // 主题
	Message string // 消息内容
}

// main 函数，程序的入口点
func main() {
	// 解析模板文件 "../templates/forms.html"
	// 路径相对于程序运行的目录（即 forms/），所以 ../templates/ 指向上一级的 templates/ 目录
	// template.Must() 包裹 ParseFiles，作用是：
	//   如果解析成功 → 返回模板对象
	//   如果解析失败 → 直接 panic，程序启动时就能发现错误，避免运行时才暴露问题
	temp := template.Must(template.ParseFiles("../templates/forms.html"))

	// 注册路由：处理根路径 "/" 的请求
	// 每次有请求到达 "/" 时，都会执行这个匿名函数
	// 参数 w：用于向客户端写入响应
	// 参数 r：包含客户端请求的所有信息（方法、表单数据、头部等）
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		// 判断请求方法是否不是 POST
		// 如果是 GET 请求（即用户第一次访问页面，还没提交表单）
		if r.Method != http.MethodPost {
			// 直接渲染模板，传入 nil（不传任何数据）
			// 此时模板中的 .Success 等字段为空，页面只显示空白表单
			temp.Execute(w, nil)
			return // 结束处理，不执行后面的代码
		}

		// ---- 以下是 POST 请求的处理逻辑（用户提交了表单） ----

		// 从表单中提取用户输入的值，存入 ContactDetails 结构体
		// r.FormValue("email") → 获取表单中 name="email" 的输入框的值
		details := ContactDetails{
			Email:   r.FormValue("email"),   // 获取邮箱
			Subject: r.FormValue("subject"), // 获取主题
			Message: r.FormValue("message"), // 获取消息
		}
		// _ 表示忽略 details 变量（此处未使用，实际项目中可存入数据库或发送邮件）
		_ = details

		// 重新渲染模板，这次传入了数据
		// 创建一个匿名结构体，包含 Success 字段设为 true
		// 模板中可以通过 {{ .Success }} 判断是否提交成功，从而显示"提交成功"提示
		temp.Execute(w, struct {
			Success bool
		}{true})
	})

	// 启动 HTTP 服务器，监听 8080 端口
	// nil 表示使用默认的路由处理器（即上面注册的 DefaultServeMux）
	http.ListenAndServe(":8080", nil)
}
