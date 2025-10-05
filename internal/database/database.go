package database

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "github.com/lib/pq"
)

func Init(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 配置连接池
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	// 测试连接
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

func Migrate(db *sql.DB) error {
	// 尝试多个可能的schema文件路径
	schemaPaths := []string{
		"schema.sql",
		filepath.Join("..", "..", "schema.sql"),
		filepath.Join(".", "schema.sql"),
	}

	var schema []byte
	var err error

	for _, schemaPath := range schemaPaths {
		if _, err := os.Stat(schemaPath); err == nil {
			schema, err = ioutil.ReadFile(schemaPath)
			if err == nil {
				break
			}
		}
	}

	if schema == nil {
		return fmt.Errorf("failed to find schema file in any of the expected locations")
	}

	// 执行迁移
	if _, err := db.Exec(string(schema)); err != nil {
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	log.Println("Database migration completed successfully")
	return nil
}
