package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "api.db")
	if err != nil {
		panic(err)
	}

	DB.SetMaxOpenConns(100)
	DB.SetMaxIdleConns(10)

	CreateTable()
}

func CreateTable() {
	createUserTable := `CREATE TABLE IF NOT EXISTS users (
    	id INTEGER PRIMARY KEY AUTOINCREMENT,
    	email TEXT UNIQUE NOT NULL,
    	password TEXT NOT NULL
    );`
	_, err := DB.Exec(createUserTable)
	if err != nil {
		panic(err)
	}

	createEventsTable := `CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		location TEXT NOT NULL,
		date_time DATETIME NOT NULL,
		name TEXT NOT NULL,
		description TEXT,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err = DB.Exec(createEventsTable)
	if err != nil {
		panic(err)
	}

	createRegistrationTable := `CREATE TABLE IF NOT EXISTS registrations (
    	id INTEGER PRIMARY KEY AUTOINCREMENT,
    	event_id INTEGER,
    	user_id INTEGER,
    	FOREIGN KEY(event_id) REFERENCES events(id) ON DELETE CASCADE,
    	FOREIGN KEY(user_id) REFERENCES users(id)
    )`
	_, err = DB.Exec(createRegistrationTable)
	if err != nil {
		panic(err)
	}
}
