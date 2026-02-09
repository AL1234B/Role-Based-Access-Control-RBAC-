package main

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitDB() {
	var err error

	DB, err = sql.Open(
		"mysql",
		"root:Alimabee@123@tcp(127.0.0.1:3306)/rbac_db",
	)
	if err != nil {
		log.Fatal(err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("DB connection failed")
	}

	log.Println("Database connected")
}
