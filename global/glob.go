package global

import "database/sql"

var (
	MyDb *sql.DB
	Conn map[string]*sql.DB
)
