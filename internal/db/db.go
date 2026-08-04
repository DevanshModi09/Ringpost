package db

import (
	"context"
	"database/sql"
	"time"
)

func New(addr string, maxOpenConns, maxIdleConns int, maxIdleTime string) (*sql.DB, error) {
	db, err := sql.Open("postgress", addr)
	if err != nil {
		return nil, err
	}
	ctx := context.WithTimeout(context.Background(), 5*time.Second)
	db.PingContext(ctx)
}
