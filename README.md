# Go Web Examples

一个全面、实用的 Go Web 开发示例集合，涵盖从最基础的 HTTP 服务器到高级中间件、WebSocket 等常见 Web 开发场景。每个示例均配有详细的中文注释，适合 Go Web 初学者快速上手，也适合有经验的开发者作为参考速查。

## 项目结构

```
Go Web Examples/
├── Hello-World/          # 最简单的 HTTP 服务器
├── HTTP-Server/          # HTTP 服务器与静态文件服务
├── Routing/              # URL 路由（gorilla/mux）
├── MySQL-Database/       # MySQL 数据库 CRUD 操作
├── templates/            # HTML 模板渲染（embed 嵌入）
├── assetsAndFiles/       # 静态资源托管
├── forms/                # 表单提交与处理
├── middleware/           # 中间件（基础版 + 进阶版）
├── sessions/             # 会话管理（Cookie-based）
├── jsons/                # JSON 编码与解码
├── websockets/           # WebSocket 回声服务
├── password-hashing/     # bcrypt 密码哈希与验证
├── static/               # 静态资源目录
├── go.mod                # Go Module 依赖管理
└── go.sum                # 依赖校验文件
```

## 示例详解

### 1. Hello World
最简 HTTP 服务器，访问 `/hello` 返回 `Hello World`。

```go
http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello World: %s\n", r.URL.Path)
})
http.ListenAndServe(":8080", nil)
```

### 2. HTTP Server
启动一个 Web 服务器并托管 `static/` 目录下的静态文件（CSS、JS、图片等）。

```go
fs := http.FileServer(http.Dir("static/"))
http.Handle("/static/", http.StripPrefix("/static/", fs))
```

### 3. Routing
使用 `gorilla/mux` 实现 RESTful 风格的路由，支持路径参数提取。

```go
r := mux.NewRouter()
r.HandleFunc("/books/{title}/page/{page}", func(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    title := vars["title"]
    page := vars["page"]
    fmt.Fprintf(w, "The %s page is %s", title, page)
})
```

### 4. MySQL Database
使用 `database/sql` + `go-sql-driver/mysql` 完成完整的数据库操作：
- 连接 MySQL
- 创建表（`CREATE TABLE`）
- 插入数据（`INSERT`）
- 查询单条与多条记录（`SELECT`）
- 删除数据（`DELETE`）

### 5. Templates
演示 Go 1.16+ 的 `embed` 特性将 HTML 模板嵌入二进制文件，结合 `html/template` 进行服务端渲染。

```go
//go:embed layout.html
var templates embed.FS

tmpl := template.Must(template.ParseFS(templates, "layout.html"))
tmpl.Execute(w, data)
```

### 6. 静态资源托管
使用 `http.FileServer` 和 `http.StripPrefix` 安全地托管静态文件目录。

### 7. Forms
完整的表单提交流程示例：GET 请求展示空表单，POST 请求处理提交数据并返回成功状态。

### 8. Middleware（中间件）

**基础版** — 函数式中间件的入门写法，通过包装 `http.HandlerFunc` 实现请求日志。

**进阶版** — 定义统一的 `Middleware` 类型，实现可链式组合的中间件体系：
- 日志中间件：记录每个请求的路径和耗时
- 方法限制中间件：限制特定路由仅接受指定 HTTP 方法
- Chain 函数：优雅地将多个中间件串联

```go
http.HandleFunc("/", Chain(Hello, Method("GET"), logger()))
```

### 9. Sessions
使用 `gorilla/sessions` 实现基于 Cookie 的会话管理，包含登录、登出和受保护页面访问控制。

### 10. JSON
演示 `encoding/json` 的序列化（结构体 → JSON）与反序列化（JSON → 结构体），通过 `/encode` 和 `/decode` 两个路由分别展示。

### 11. WebSockets
使用 `gorilla/websocket` 搭建 WebSocket 回声服务（Echo Server），客户端发什么服务端原样返回，同时提供前端测试页面。

### 12. Password Hashing
使用 `golang.org/x/crypto/bcrypt` 实现密码的安全存储与验证：
- `bcrypt.GenerateFromPassword()` — 生成哈希
- `bcrypt.CompareHashAndPassword()` — 验证密码

## 技术栈

| 类别 | 技术 |
|------|------|
| 语言 | Go 1.26 |
| HTTP 路由 | `net/http`、`gorilla/mux` |
| 数据库 | MySQL（`go-sql-driver/mysql`） |
| 模板引擎 | `html/template` + `embed` |
| WebSocket | `gorilla/websocket` |
| 会话管理 | `gorilla/sessions` |
| 密码加密 | `golang.org/x/crypto/bcrypt` |

## 快速开始

```bash
# 克隆仓库
git clone https://github.com/your-username/Go-Web-Examples.git
cd Go-Web-Examples

# 运行任意示例
cd Hello-World
go run main.go

# 浏览器访问 http://localhost:8080/hello
```

> 部分示例（如 MySQL、Forms、WebSockets）需要配合对应目录下的模板文件或外部服务运行，请参照各目录内的注释说明。

## 学习建议

推荐按以下顺序阅读：

1. **Hello World** — 了解 Go HTTP 服务器的基本结构
2. **HTTP Server** — 掌握路由注册与静态文件服务
3. **Routing** — 学习第三方路由库的使用
4. **Templates** — 掌握服务端渲染
5. **Forms** — 理解表单提交流程
6. **JSON** — 前后端数据交互的基础
7. **Middleware** — 理解请求拦截与处理链
8. **Sessions** — 实现用户认证
9. **MySQL Database** — 数据库操作入门
10. **Password Hashing** — 密码安全存储
11. **WebSockets** — 实时双向通信
12. **静态资源托管** — 生产环境的静态文件部署

## 许可

MIT License
