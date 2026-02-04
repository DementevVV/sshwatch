package db

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	sql *sql.DB
}

func Open(path string) (*DB, error) {
	d, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	if _, err := d.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		_ = d.Close()
		return nil, err
	}
	if err := applyMigrations(d); err != nil {
		_ = d.Close()
		return nil, err
	}
	return &DB{sql: d}, nil
}

func (d *DB) Close() error {
	if d == nil || d.sql == nil {
		return nil
	}
	return d.sql.Close()
}

func (d *DB) Exec(query string, args ...any) error {
	if d == nil || d.sql == nil {
		return fmt.Errorf("db is not initialized")
	}
	_, err := d.sql.Exec(query, args...)
	return err
}

func (d *DB) Query(query string, args ...any) (*sql.Rows, error) {
	if d == nil || d.sql == nil {
		return nil, fmt.Errorf("db is not initialized")
	}
	return d.sql.Query(query, args...)
}

func (d *DB) QueryRow(query string, args ...any) (*sql.Row, error) {
	if d == nil || d.sql == nil {
		return nil, fmt.Errorf("db is not initialized")
	}
	return d.sql.QueryRow(query, args...), nil
}
