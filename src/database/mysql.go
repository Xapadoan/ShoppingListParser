package database

import (
	"database/sql"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func GetDB() (*sql.DB, error) {
	if db != nil {
		return db, nil
	}

	dbDSN := os.Getenv("GOOSE_DBSTRING")
	db, openErr := sql.Open("mysql", dbDSN)

	if openErr != nil {
		return nil, openErr
	}

	return db, nil
}

func ToAnySlice[T any](values []T) []any {
	result := make([]any, len(values))
	for i, v := range values {
		result[i] = v
	}
	return result
}
