package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "api.db")
	if err != nil {
		panic("Could not connect to the database.")
	}
	DB.SetMaxOpenConns(10)
	DB.SetConnMaxIdleTime(5)
	createTable()
}
func createTable() {
	createUsersTable := `
	DROP TABLE IF EXISTS users;
	CREATE TABLE IF NOT EXISTS users(
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	email TEXT NOT NULL,
	password TEXT NOT NULL
	)
	`
	_, err := DB.Exec(createUsersTable)
	fmt.Println(err)
	tableRows, err := DB.Query("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name;")
	fmt.Println("Tables in the database:")
	for tableRows.Next() {
		var tableName string
		if err := tableRows.Scan(&tableName); err != nil {
			log.Fatal(err)
		}

		fmt.Printf("\nTable: %s\n", tableName)
		fmt.Println("Columns:")

		// Step 2: For each table, get columns
		colQuery := fmt.Sprintf("PRAGMA table_info(%s);", tableName)
		colRows, err := DB.Query(colQuery)
		if err != nil {
			log.Fatal(err)
		}

		for colRows.Next() {
			var cid int
			var name, ctype string
			var notnull, pk int
			var dfltValue sql.NullString

			if err := colRows.Scan(&cid, &name, &ctype, &notnull, &dfltValue, &pk); err != nil {
				log.Fatal(err)
			}

			fmt.Printf(" - %s (%s)\n", name, ctype)
		}
		colRows.Close()
	}
	if err != nil {
		panic("Could not create users table to the database.")
	}
	createEventsTable := `
	CREATE TABLE IF NOT EXISTS events(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		location TEXT NOT NULL,
		dateTime DATETIME NOT NULL,
		user_id INTEGER,
		FOREIGN KEY (user_id) REFERENCES users(id)
	)
	`
	_, err = DB.Exec(createEventsTable)
	fmt.Println(err)
	if err != nil {
		panic("Could not create to the database table.")
	}
	createRegistrationsTable := `
	CREATE TABLE IF NOT EXISTS registrations (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	event_id INTEGER,
	user_id INTEGER,
	FOREIGN KEY(event_id) REFERENCES events(id),
	FOREIGN KEY(user_id) REFERENCES users(id)
	)
	`
	_, err = DB.Exec(createRegistrationsTable)
	if err != nil {
		fmt.Print(err.Error())
		panic("Could not create the registration table.")
	}
}
