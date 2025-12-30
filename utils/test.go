package utils

import (
	"database/sql"
	"fmt"
)

func DemoTable(db *sql.DB) bool {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS demo (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    last_name TEXT NOT NULL,
    first_name TEXT
);

	`)
	if err != nil {
		panic(err)
	}
	_, err = db.Exec(`
	INSERT INTO demo (last_name, first_name) VALUES ('Mandal', 'Bhaskar')`)
	if err != nil {
		panic(err)
	}
	return true
}

func ReadDemo(db *sql.DB) {
	row, err := db.Query("select * from demo")
	if err != nil {
		panic(err)
	}
	defer row.Close()
	fmt.Println("Reading demo table:")
	for row.Next() {
		var id int
		var lastName, firstName string
		err := row.Scan(&id, &lastName, &firstName)
		if err != nil {
			panic(err)
		}
		// Process the data as needed
		fmt.Printf("name: %v %v and id: %v \n", firstName, lastName, id)
	}
}
