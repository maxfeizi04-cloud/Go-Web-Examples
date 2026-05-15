// 声明主包，Go 程序的入口
package main

// 导入所需的包
import (
	"encoding/json" // 提供 JSON 编码（序列化）和解码（反序列化）功能
	"fmt"           // 用于格式化输出
	"net/http"      // 提供 HTTP 服务端实现
)

// ============================================================
// 定义 User 结构体，表示用户信息
// 结构体标签（tag）中的 `json:"xxx"` 指定了 JSON 序列化/反序列化时的字段名
// 例如：Go 中的 FirstName → JSON 中的 firstname
// ============================================================

type User struct {
	FirstName string `json:"firstname"` // JSON 中字段名为 "firstname"
	LastName  string `json:"lastname"`  // JSON 中字段名为 "lastname"
	Age       int    `json:"age"`       // JSON 中字段名为 "age"
}

// main 函数，程序的入口点
func main() {

	// ============================================================
	// 路由一：/decode —— 将 JSON 解码为 Go 结构体（反序列化）
	// ============================================================
	http.HandleFunc("/decode", func(w http.ResponseWriter, r *http.Request) {
		// 声明一个 User 类型的变量，用于存储解码后的数据
		var user User

		// JSON 解码过程：
		// r.Body → 请求体（包含客户端发来的 JSON 数据）
		// json.NewDecoder(r.Body) → 创建一个 JSON 解码器，读取请求体
		// .Decode(&user) → 将 JSON 数据解码并填充到 user 结构体中
		//                  &user 传指针，以便 Decode 直接修改 user 的字段
		json.NewDecoder(r.Body).Decode(&user)

		// 将解码后的数据以纯文本格式写回响应
		// 例如输出：Peter Peterson is 18 years old
		fmt.Fprintf(w, "%s %s is %d years old", user.FirstName, user.LastName, user.Age)
	})

	// ============================================================
	// 路由二：/encode —— 将 Go 结构体编码为 JSON（序列化）
	// ============================================================
	http.HandleFunc("/encode", func(w http.ResponseWriter, r *http.Request) {
		// 创建一个 User 实例
		peter := User{
			FirstName: "Peter",
			LastName:  "Peterson",
			Age:       18,
		}

		// JSON 编码过程：
		// w → 响应写入器，编码后的 JSON 直接写入响应体发送给客户端
		// json.NewEncoder(w) → 创建一个 JSON 编码器，输出目标为 w
		// .Encode(peter) → 将 peter 结构体编码为 JSON 并写入响应
		// 输出结果：{"firstname":"Peter","lastname":"Peterson","age":18}
		json.NewEncoder(w).Encode(peter)
	})

	// 启动 HTTP 服务器，监听 8080 端口
	http.ListenAndServe(":8080", nil)
}
