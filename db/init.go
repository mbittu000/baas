package db

import (
	"baas/global"
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func Init() {
	var err error
	db, err := sql.Open(
		"sqlite3",
		"./sql/admin/admin.db?_journal_mode=WAL&_synchronous=NORMAL",
	)
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS client (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		business TEXT NOT NULL,
		address TEXT NOT NULL,
		plan INTEGER NOT NULL,
		start INTEGER NOT NULL,
		end INTEGER NOT NULL,
		pages INTEGER NOT NULL,
		db TEXT,
		phone TEXT NOT NULL,
		domain TEXT NOT NULL,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP
	);
	`)
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS tabs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	structure TEXT NOT NULL,
	client INTEGER NOT NULL,
	public BOOLEAN NOT NULL,
	created_at TEXT DEFAULT CURRENT_TIMESTAMP
	);
	`)
	if err != nil {
		log.Fatal(err)
	}
	global.MyDb = db
}

func Cinit(uid string) (*sql.DB, error) {
	q := fmt.Sprintf("./sql/client/%s.db?_journal_mode=WAL&_synchronous=NORMAL", uid)
	db, err := sql.Open(
		"sqlite3",
		q,
	)
	if err != nil {
		return nil, err
	}
	return db, nil
}
