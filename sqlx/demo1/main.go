package main

import (
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

// 编写Go代码，使用Sqlx查询 employees 表中所有部门为 "技术部" 的员工信息，并将结果映射到一个自定义的 Employee 结构体切片中
type Employees struct {
	Id         int
	Name       string
	Department string
	Salary     int
}

// 编写Go代码，使用Sqlx查询 employees 表中工资最高的员工信息，并将结果映射到一个 Employee 结构体中
func getHighestPaidEmployees(db *sqlx.DB) (*Employees, error) {
	var employee Employees
	err := db.Get(&employee, "SELECT * FROM employees ORDER BY salary DESC LIMIT 1")
	if err != nil {
		return nil, err
	}
	return &employee, nil
}

func main() {
	//连接数据库
	db, err := sqlx.Connect("mysql", "root:123456@tcp(127.0.0.1:3306)/student")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 查询技术部员工
	var employees []Employees
	err = db.Select(&employees, "SELECT * FROM employees WHERE department = ?", "技术部")
	if err != nil {
		log.Fatal(err)
	}

	// 打印结果
	for _, emp := range employees {
		fmt.Printf("ID: %d, Name: %s, Department: %s, Salary: %d\n",
			emp.Id, emp.Name, emp.Department, emp.Salary)
	}

	//打印工资最高的员工信息
	HighestPaid, _ := getHighestPaidEmployees(db)
	fmt.Printf("ID: %d, Name: %s, Department: %s, Salary: %d\n",
		HighestPaid.Id, HighestPaid.Name, HighestPaid.Department, HighestPaid.Salary)
}
