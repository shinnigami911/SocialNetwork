package db

import (
	"github.com/shinnigami911/SocialNetwork/internal/configs"
	"context"
	"database/sql"
	"time"
)

func NewDbConnection(cfg *configs.Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.Db.Addr)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(cfg.Db.MaxOpenConns)
	duration, err := time.ParseDuration(cfg.Db.MaxIdleTime)
	if err != nil {
		return nil, err
	}
	db.SetConnMaxIdleTime(duration)
	db.SetMaxIdleConns(cfg.Db.MaxIdleConns)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err = db.PingContext(ctx); err != nil {
		return nil, err
	}
	return db, nil
}
