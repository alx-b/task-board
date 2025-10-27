package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func NewDB(inMemory bool) *DB {
	path := "./myDB.sqlite3"
	if inMemory {
		path = ":memory:"
	}
	db, err := sql.Open("sqlite", path)

	if err != nil {
		fmt.Println("error: sql.Open: ", err)
	}

	stringQueries := []string{
		`CREATE TABLE IF NOT EXISTS projects (
	id INTEGER PRIMARY KEY,
	name TEXT UNIQUE,
	insertDate TEXT,
	possibleStatuses TEXT NOT NULL
	)`,
		`CREATE TABLE IF NOT EXISTS tasks (
	id INTEGER PRIMARY KEY,
	name TEXT NOT NULL,
	description TEXT,
	status TEXT NOT NULL,
	insertDate TEXT,
	project TEXT NOT NULL
	)`,
	}

	for i := range stringQueries {
		if _, err := db.Exec(stringQueries[i]); err != nil {
			fmt.Println("error: ", err)
		}
	}

	return &DB{conn: db}
}

func (db *DB) Close() error {
	return db.conn.Close()
}
