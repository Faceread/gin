package main

import (
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

//1. 定义一个 Book 结构体，包含与 books 表对应的字段

type Book struct {
	ID     int
	Title  string
	Author string
	Price  float64
}

// 2.编写Go代码，使用Sqlx执行一个复杂的查询，例如查询价格大于 50 元的书籍，并将结果映射到 Book 结构体切片中，确保类型安全
func main() {
	//连接数据库
	db, err := sqlx.Connect("mysql", "root:123456@tcp(127.0.0.1:3306)/student")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 查询价格大于 50 元的书籍
	var books []Book
	err = db.Select(&books, "SELECT * FROM books WHERE price > ?", 50)
	if err != nil {
		log.Fatal(err)
	}

	// 打印结果
	for _, book := range books {
		fmt.Printf("ID: %d, Title: %s, Author: %s, Price: %.2f\n",
			book.ID, book.Title, book.Author, book.Price)
	}
}
