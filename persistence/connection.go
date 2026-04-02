package persistence

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

type DBConnectionOptions struct {
	User     string
	Password string
	Host     string
	Port     int
	Database string
}

func NewDBConnection(options DBConnectionOptions) (*sql.DB, error) {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", options.User, options.Password, options.Host, options.Port, options.Database)

	db, err := sql.Open("postgres", connString)

	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	return db, nil
}
