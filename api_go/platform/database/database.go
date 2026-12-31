// Package database opens the database and brings its tables up to date.
package database

import (
	"database/sql"
	"log"
	"strconv"
	"time"

	"api_go/config"
	migrations "api_go/data/sql"

	"github.com/go-sql-driver/mysql"
	"github.com/pressly/goose/v3"
)

func Open(config config.AppConfigDatabase) *sql.DB {
	address := mysql.Config{
		User:                 config.User,
		Passwd:               config.Password,
		Net:                  "tcp",
		Addr:                 config.Host + ":" + strconv.Itoa(config.Port),
		DBName:               config.Database,
		AllowNativePasswords: true,
		ParseTime:            true,
		// All migrations create tables with utf8mb4_general_ci. MySQL 8 servers
		// otherwise default the connection charset to utf8mb4_0900_ai_ci, which
		// makes `WHERE col = ?` crash with "Illegal mix of collations" because
		// the literal adopts the connection collation. Pinning the connection
		// to match the table collation avoids the mismatch.
		Collation: "utf8mb4_general_ci",
	}
	db, err := sql.Open("mysql", address.FormatDSN())
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	db.SetConnMaxLifetime(3 * time.Minute)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)
	if err := db.Ping(); err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	if err := goose.SetDialect("mysql"); err != nil {
		log.Fatalf("migrations: %v", err)
	}
	goose.SetBaseFS(migrations.EmbedMigrations)
	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatalf("migrations: %v", err)
	}
	return db
}
