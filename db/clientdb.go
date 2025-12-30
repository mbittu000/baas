package db

import (
	"baas/global"
	"fmt"
	"strings"
)

func CreateTable(uid string, q string) error {
	_, err := global.Conn[uid].Exec(q)
	if err != nil {
		return err
	}
	return nil
}

func Insert(tab string, data map[string]any, uid string) error {
	cols := make([]string, 0, len(data))
	placeholders := make([]string, 0, len(data))
	args := make([]any, 0, len(data))

	for k, v := range data {
		cols = append(cols, k)
		placeholders = append(placeholders, "?")
		args = append(args, v)
	}

	query := fmt.Sprintf(
		"INSERT INTO demo (%s) VALUES (%s)",
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "),
	)
	_, err := global.Conn[uid].Exec(query, args...)
	if err != nil {
		return err
	}
	return nil
}
