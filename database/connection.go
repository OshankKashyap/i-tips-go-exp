package database

import (
	"database/sql"
	"fmt"
	"itips-go-demo/config"
	"log"

	_ "github.com/lib/pq"
)

func GetDbConnection() *sql.DB {
	var sslModeStr string

	sslmode := config.EnvVars["SSLMODE"]
	if sslmode == "true" {
		sslModeStr = "enable"
	} else if sslmode == "false" {
		sslModeStr = "disable"
	} else {
		log.Fatal("SSL Mode is not set")
	}

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		config.EnvVars["HOST"],
		config.EnvVars["PORT"],
		config.EnvVars["USER"],
		config.EnvVars["PASSWORD"],
		config.EnvVars["DBNAME"],
		sslModeStr,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	return db
}
