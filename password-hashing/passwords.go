// 声明主包，Go 程序的入口
package main

// 导入所需的包
import (
	"fmt" // 用于格式化输出

	"golang.org/x/crypto/bcrypt" // bcrypt 加密库，用于密码哈希和验证
)

// ============================================================
// HashPassword 函数：将明文密码转为 bcrypt 哈希值
// 参数：password string → 原始明文密码
// 返回值：string → 哈希后的字符串；error → 错误信息
//
// bcrypt 的特点：
//  1. 每次哈希结果不同（内部自动加随机盐）
//  2. 不可逆（无法从哈希值反推出密码）
//  3. 第二个参数 14 是 cost 值，越大越安全但越慢
//
// ============================================================

func HashPassword(password string) (string, error) {
	// GenerateFromPassword 执行哈希操作
	// 参数1：[]byte(password) → 将密码字符串转为字节切片
	// 参数2：14 → cost 因子，控制哈希的计算复杂度
	// 返回值：哈希后的字节切片 + 错误信息
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	// 将字节切片转为字符串返回
	return string(bytes), err
}

// ============================================================
// CheckPasswordHash 函数：验证密码是否匹配哈希值
// 参数：password string → 用户输入的明文密码
//
//	hash string    → 数据库中存储的哈希值
//
// 返回值：bool → true 表示密码匹配，false 表示不匹配
//
// 工作原理：
//
//	bcrypt 从 hash 中提取原始的盐值和 cost 因子
//	用相同的盐和 cost 对 password 重新哈希
//	比较两个哈希值是否一致
//
// ============================================================

func CheckPasswordHash(password, hash string) bool {
	// CompareHashAndPassword 比较哈希值和密码
	// 如果匹配，返回 nil（无错误）；不匹配则返回错误
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	// err == nil 表示密码正确，返回 true
	return err == nil
}

// main 函数，程序的入口点
func main() {
	// 定义一个明文密码
	password := "secret"

	// 将密码哈希加密
	hash, err := HashPassword(password)
	if err != nil {
		panic(err) // 哈希失败则程序崩溃
	}

	// 打印原始密码
	fmt.Println("password: ", password)
	// 打印哈希后的值（一长串乱码）
	// 例如：$2a$14$N9qo8uLOickgx2ZMRZoMye...
	fmt.Println("Password Hash:", hash)

	// 验证密码是否与哈希值匹配
	match := CheckPasswordHash(password, hash)
	// 输出 true，表示密码验证通过
	fmt.Println("Match: ", match)
}
