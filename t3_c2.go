package main

import (
	"fmt"
	"github.com/jmoiron/sqlx"
	"log"
)

// Sqlx入门
// 题目1：使用SQL扩展库进行查询
//    假设你已经使用Sqlx连接到一个数据库，并且有一个 employees 表，包含字段 id 、 name 、 department 、 salary 。
//       要求 ：
//			编写Go代码，使用Sqlx查询 employees 表中所有部门为 "技术部" 的员工信息，并将结果映射到一个自定义的 Employee 结构体切片中。
//			编写Go代码，使用Sqlx查询 employees 表中工资最高的员工信息，并将结果映射到一个 Employee 结构体中。
// 题目2：实现类型安全映射
//    假设有一个 books 表，包含字段 id 、 title 、 author 、 price 。
//		要求 ：
//			定义一个 Book 结构体，包含与 books 表对应的字段。
//			编写Go代码，使用Sqlx执行一个复杂的查询，例如查询价格大于 50 元的书籍，并将结果映射到 Book 结构体切片中，确保类型安全。

type Employee struct {
	Id         string `db:"id"`
	Name       string `db:"name"`
	Department string `db:"department"`
	Salary     int    `db:"salary"`
}

var dbSqlx *sqlx.DB

func init() {
	// 连接格式: "用户名:密码@tcp(地址:端口)/数据库名?参数"
	dsn := "root:123456@tcp(127.0.0.1:3306)/gorm?charset=utf8mb4&parseTime=True"
	var err error
	// 建立连接
	dbSqlx, err = sqlx.Connect("mysql", dsn)
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}

	// 测试连接
	err = dbSqlx.Ping()
	if err != nil {
		log.Fatalf("ping失败: %v", err)
	}

	dbSqlx.SetMaxOpenConns(10)
	dbSqlx.SetMaxIdleConns(5)
	fmt.Println("数据库连接成功")
}

func f21() {
	defer dbSqlx.Close()
	// 1. 查询 employees 表中所有部门为 "技术部" 的员工信息
	var employees []Employee
	err := dbSqlx.Select(&employees, "select id,name,department,salary from employees where department=?", "技术部")
	if err != nil {
		return
	}
	fmt.Printf("employees 表中所有部门为 \"技术部\" 的员工信息有%d条\n", len(employees))
	// 2.查询 employees 表中工资最高的员工信息
	var employee Employee
	err = dbSqlx.Get(&employee, "select id,name,department,salary from employees where salary = (select max(salary) from employees)")
	if err != nil {
		return
	}
	fmt.Printf("employees 表中工资最高的员工信息=%v", employee)
}

type Book struct {
	Id     string `db:"id"`
	Title  string `db:"title"`
	Author string `db:"author"`
	Price  int    `db:"price"`
}

func f22() {
	defer dbSqlx.Close()
	var books []Book
	err := dbSqlx.Select(&books, "select id,title,author,price from books where price> ? ORDER BY price DESC", 50)
	if err != nil {
		return
	}
	for _, book := range books {
		if book.Price < 0 {
			_ = fmt.Errorf("无效价格值: %v", book.Price)
		}
		fmt.Printf("ID: %s, 书名: %s, 作者: %s, 价格: %d\n",
			book.Id, book.Title, book.Author, book.Price)
	}
}
