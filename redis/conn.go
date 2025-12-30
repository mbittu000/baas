package redis

import (
	"baas/db"
	"baas/global"
	"fmt"
)

func OpenConn() {
	row, err := global.MyDb.Query("select db from client;")
	if err != nil {
		panic(err)
	}
	defer row.Close()
	for row.Next() {
		var uid string
		row.Scan(&uid)
		db, err := db.Cinit(uid)
		if err != nil {
			fmt.Printf("something wrong with uuid:%s", uid)
		}
		global.Conn[uid] = db
	}
}
