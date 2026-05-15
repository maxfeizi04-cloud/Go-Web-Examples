package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	// 格式: "用户名:密码@tcp(主机:端口)/数据库名?参数"
	db, err := sql.Open("mysql", "root:123456@tcp(127.0.0.1:3306)/itcast?charset=utf8mb4&parseTime=True")
	if err != nil {
		fmt.Println(err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("成功连接到 MySQL")
	{
		query := `CREATE TABLE users (
    			id INT AUTO_INCREMENT PRIMARY KEY,
    			username TEXT NOT NULL,
    			password TEXT NOT NULL,
    			create_at DATETIME
    			
    );`
		_, err = db.Exec(query)
		if err != nil {
			fmt.Println("数据库表创建失败", err)
		}
	}
	{
		username := "johndoe"
		password := "secret"
		createAt := time.Now()

		result, err := db.Exec(`INSERT INTO users (username, password, create_at) VALUES (?, ?, ?)`, username, password, createAt)
		if err != nil {
			fmt.Println("插入数据失败", err)
		}
		userId, err := result.LastInsertId()
		if err != nil {
			fmt.Println("获取Id失败", err)
		}
		fmt.Println(userId)
	}

	{
		var (
			id       int
			username string
			password string
			createAt time.Time
		)
		query := `SELECT id, username, password, create_at FROM users WHERE id = ?`
		err = db.QueryRow(query, 1).Scan(&id, &username, &password, &createAt)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(id, username, password, createAt)
	}
	{
		type user struct {
			id       int
			username string
			password string
			createAt time.Time
		}
		rows, err := db.Query(`SELECT id, username, password, create_at FROM users`)
		if err != nil {
			log.Fatal(err)
		}
		defer rows.Close()

		var users []user
		for rows.Next() {
			var u user

			err = rows.Scan(&u.id, &u.username, &u.password, &u.createAt)
			if err != nil {
				log.Fatal(err)
			}
			users = append(users, u)
		}
		if err := rows.Err(); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%#v\n", users)
	}
	{
		_, err := db.Exec(`DELETE FROM users WHERE id = ?`, 1)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("删除成功 id = %d\n", 1)
	}

}
