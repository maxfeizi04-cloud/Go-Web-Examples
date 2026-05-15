// 声明主包，Go 程序的入口
package main

// 导入所需的包
import (
	"fmt"      // 用于格式化打印
	"net/http" // 提供 HTTP 服务端实现

	"github.com/gorilla/websocket" // 第三方 WebSocket 库，提供 WebSocket 协议支持
)

// ============================================================
// 创建 WebSocket 升级器（Upgrader）
// WebSocket 通信前需要先通过 HTTP 连接，再"升级"为 WebSocket 连接
// Upgrader 负责完成这个升级过程
// ============================================================
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024, // 读取缓冲区大小：1024 字节（每次最多读取 1024 字节的消息）
	WriteBufferSize: 1024, // 写入缓冲区大小：1024 字节（每次最多写入 1024 字节的消息）
}

// main 函数，程序的入口点
func main() {

	// ============================================================
	// 路由一：/echo —— WebSocket 回声服务
	// 接收客户端发来的消息，原样返回（echo）
	// ============================================================
	http.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		// 将普通的 HTTP 连接升级为 WebSocket 连接
		// w：HTTP 响应写入器
		// r：HTTP 请求
		// nil：可选的响应头，这里不设置
		// conn：升级后的 WebSocket 连接对象，后续通过它收发消息
		conn, _ := upgrader.Upgrade(w, r, nil)

		// 无限循环，持续监听客户端消息
		// WebSocket 是长连接，不像 HTTP 请求-响应后就断开
		for {
			// 从客户端读取一条消息
			// 返回值：
			//   msgType → 消息类型（文本消息 TextMessage 或二进制消息 BinaryMessage）
			//   msg     → 消息内容（字节切片）
			//   err     → 错误信息（客户端断开时会返回错误）
			msgType, msg, err := conn.ReadMessage()
			if err != nil {
				return // 读取失败（通常意味着客户端断开连接），退出循环
			}

			// 打印发送者的远程地址和消息内容
			// 例如：127.0.0.1:54321 sent: Hello
			fmt.Printf("%s sent: %s\n", conn.RemoteAddr(), string(msg))

			// 将收到的消息原样发回客户端（回声）
			// msgType：保持与客户端发送的消息类型一致
			// msg：原样返回消息内容
			if err = conn.WriteMessage(msgType, msg); err != nil {
				return // 写入失败，退出循环
			}
		}
	})

	// ============================================================
	// 路由二：/ —— 提供 WebSocket 测试页面
	// 返回 ../templates/websockets.html 文件
	// 该 HTML 页面中包含 JavaScript 代码，用于建立 WebSocket 连接
	// ============================================================
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// ServeFile 将指定文件的内容作为 HTTP 响应返回给客户端
		http.ServeFile(w, r, "../templates/websockets.html")
	})

	// 启动 HTTP 服务器，监听 8080 端口
	http.ListenAndServe(":8080", nil)
}
