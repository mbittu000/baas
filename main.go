package main

import (
	"baas/db"
	"baas/global"
	"baas/redis"
)

func main() {
	// app := fiber.New()
	db.Init()
	redis.OpenConn()
	defer global.MyDb.Close()
	// app.Listen(":8080")
}
