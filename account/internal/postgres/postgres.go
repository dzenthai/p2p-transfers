package postgres

import (
	"account/internal/config"
	"context"
	"database/sql"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func OpenDB(dbcfg config.DB) (*sql.DB, error) {
	db, err := sql.Open("pgx", dbcfg.DBDSN)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(dbcfg.DBMaxOpenConns)
	db.SetMaxIdleConns(dbcfg.DBMaxIdleConns)
	db.SetConnMaxIdleTime(dbcfg.DBMaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		return nil, err
	}

	return db, nil
}
