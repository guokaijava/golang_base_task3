package main

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/ymzuiku/hit"
	"log"
	"strconv"
)

// SQL语句练习
//  1. 基本CRUD操作
//     假设有一个名为 students 的表，包含字段 id （主键，自增）、 name （学生姓名，字符串类型）、 age （学生年龄，整数类型）、 grade （学生年级，字符串类型）。
//     要求:
//     编写SQL语句向 students 表中插入一条新记录，学生姓名为 "张三"，年龄为 20，年级为 "三年级"。
//     编写SQL语句查询 students 表中所有年龄大于 18 岁的学生信息。
//     编写SQL语句将 students 表中姓名为 "张三" 的学生年级更新为 "四年级"。
//     编写SQL语句删除 students 表中年龄小于 15 岁的学生记录。
//  2. 事务语句
//     假设有两个表： accounts 表（包含字段 id 主键， balance 账户余额）和 transactions 表（包含字段 id 主键， from_account_id 转出账户ID， to_account_id 转入账户ID， amount 转账金额）
//     要求:
//     编写一个事务，实现从账户 A 向账户 B 转账 100 元的操作。在事务中，需要先检查账户 A 的余额是否足够，如果足够则从账户 A 扣除 100 元，向账户 B 增加 100 元，并在 transactions 表中记录该笔转账信息。如果余额不足，则回滚事务

type Student struct {
	ID    int
	Name  string
	Age   int
	Grade string
}

var db *sql.DB

func initDB() {
	var err error
	dsn := "root:123456@tcp(127.0.0.1:3306)/gorm?charset=utf8mb4&parseTime=True"
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	fmt.Println("数据库连接成功")
}
func f11() {
	initDB()
	defer db.Close()
	// 1.创建学生
	newStudent := Student{Name: "张三", Age: 20, Grade: "三年级"}
	id, err := createStudent(newStudent)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("创建学生成功，ID: %d\n", id)
	// 2.查找大于18岁学生
	students, err := getStudents()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("查询结果: %+v\n", students)
	// 3.姓名为 "张三" 的学生年级更新为 "四年级"
	result, err := updateStudent(Student{Name: "张三", Grade: "四年级"})
	if err != nil {
		return
	}
	fmt.Println(hit.If(result >= 1, "更新成功", "更新失败"))
	// 4.删除年龄小于 15 岁的学生记录
	result1, err := deleteStudent()
	if err != nil {
		return
	}
	fmt.Println("删除了" + strconv.FormatInt(result1, 10) + "条数据")
}

func f12() {
	initDB()
	defer db.Close()

	err := transferMoney(db, "A", "B", 100)
	if err != nil {
		log.Printf("转账失败: %v", err)
	} else {
		fmt.Println("转账成功")
	}

}
func transferMoney(db *sql.DB, fromAccount string, toAccount string, amount float64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = tx.Rollback()
			if err != nil {
				log.Fatal(err)
			}
		}
	}()
	// 检查账户A余额
	var balance float64
	err = tx.QueryRow("SELECT balance FROM accounts WHERE account_id = ?", fromAccount).Scan(&balance)
	if err != nil {
		return err
	}
	if balance < amount {
		return fmt.Errorf("账户%s余额不足", fromAccount)
	}
	// 从账户A扣款
	_, err = tx.Exec("UPDATE accounts SET balance = balance - ? WHERE account_id = ?", amount, fromAccount)
	if err != nil {
		return err
	}
	// 向账户B存款
	_, err = tx.Exec("UPDATE accounts SET balance = balance + ? WHERE account_id = ?", amount, toAccount)
	if err != nil {
		return err
	}
	// 记录交易
	_, err = tx.Exec("INSERT INTO transactions (from_account_id, to_account_id, amount) VALUES (?, ?, ?)",
		fromAccount, toAccount, amount)
	if err != nil {
		return err
	}
	return tx.Commit()
}
func updateStudent(student Student) (int64, error) {
	result, err := db.Exec("UPDATE students SET grade=? WHERE name=?",
		student.Grade, student.Name)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func deleteStudent() (int64, error) {
	result, err := db.Exec("DELETE FROM students WHERE age < 15")
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
func getStudents() ([]Student, error) {
	var students []Student
	rows, err := db.Query("SELECT id, name, age, grade FROM students WHERE age > ?", 18)
	defer rows.Close()
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Name, &s.Age, &s.Grade); err != nil {
			log.Fatal(err)
		}
		students = append(students, s)
	}
	return students, err
}
func createStudent(student Student) (int64, error) {
	result, err := db.Exec("INSERT INTO students(name, age, grade) VALUES(?, ?, ?)",
		student.Name, student.Age, student.Grade)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
