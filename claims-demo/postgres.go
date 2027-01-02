package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	table = `create table if not exists visits (id int primary key check (id = 1), count bigint not null)`
	visit = `insert into visits values (1, 1) on conflict (id) do update set count = visits.count + 1 returning count`
)

// postgres counts visits. Where the database is and who we are is in PGHOST, PGUSER and so on, from the claim's ConfigMap. There is no password:
// PGSSLCERT is a file with a certificate for an hour, which pgx reads again for each new connection.
func postgres() (show, error) {
	db, err := sql.Open("pgx", "")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(5)
	return func(ctx context.Context) (string, error) {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if _, err := db.ExecContext(ctx, table); err != nil {
			return "", err
		}
		var n int64
		if err := db.QueryRowContext(ctx, visit).Scan(&n); err != nil {
			return "", err
		}
		return fmt.Sprintf("visit %d", n), nil
	}, nil
}
