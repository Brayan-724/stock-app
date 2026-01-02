package backend

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Conn interface {
	Exec(sql string, args ...any) (pgconn.CommandTag, error)
	Query(sql string, args ...any) (pgx.Rows, error)
	QueryRow(sql string, args ...any) pgx.Row
}

type DB struct {
	Conn *pgxpool.Pool
	Ctx  context.Context
}

func ConnectDb(config *Config) (*DB, error) {
	ctx := context.Background()
	conn, err := pgxpool.New(ctx, config.dbConn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect database %s", err)
	}

	db := DB{
		Conn: conn,
		Ctx:  ctx,
	}

	return &db, nil
}

func (db *DB) Begin() (Tx, error) {
	tx, err := db.Conn.Begin(db.Ctx)
	if err != nil {
		return Tx{}, err
	}

	return Tx{
		Conn: tx,
		Ctx:  db.Ctx,
	}, nil
}

func (db *DB) Close() {
	db.Conn.Close()
}

func (db *DB) Query(sql string, args ...any) (pgx.Rows, error) {
	return db.Conn.Query(db.Ctx, sql, args...)
}

func (db *DB) QueryRow(sql string, args ...any) pgx.Row {
	return db.Conn.QueryRow(db.Ctx, sql, args...)
}

type Tx struct {
	Conn pgx.Tx
	Ctx  context.Context
}

func (tx *Tx) Commit() error {
	return tx.Conn.Commit(tx.Ctx)
}

func (tx *Tx) Exec(sql string, args ...any) (pgconn.CommandTag, error) {
	return tx.Conn.Exec(tx.Ctx, sql, args...)
}

func (tx *Tx) Query(sql string, args ...any) (pgx.Rows, error) {
	return tx.Conn.Query(tx.Ctx, sql, args...)
}

func (tx *Tx) QueryRow(sql string, args ...any) pgx.Row {
	return tx.Conn.QueryRow(tx.Ctx, sql, args...)
}

func (tx *Tx) Rollback() error {
	return tx.Conn.Rollback(tx.Ctx)
}

// Very simple query builder, just for dinamic filtering
type QueryBuilder struct {
	Sql  string
	Args []any
}

func (builder *QueryBuilder) Var(v any) string {
	builder.Args = append(builder.Args, v)
	return fmt.Sprintf("$%d", len(builder.Args))
}

// first argument is always sql, then the even arguments are variables and
// the odd ones are sql
func (builder *QueryBuilder) Append(extra ...any) {
	for i, arg := range extra {
		if i%2 == 0 {
			switch arg := arg.(type) {
			case string:
				builder.Sql = builder.Sql + arg
			default:
				log.Println("Expected sql/string argument")
			}
		} else {
			builder.Sql = builder.Sql + builder.Var(arg)
		}
	}
}
