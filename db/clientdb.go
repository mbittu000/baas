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

func ReadOne(tab string, needs string, key string, val any, uid string) (map[string]any, error) {
	q := fmt.Sprintf("select %s from %s where %s=? limit 1", needs, tab, key)
	row, err := global.Conn[uid].Query(q, val)
	if err != nil {
		return map[string]any{}, err
	}
	defer row.Close()
	keys := strings.Split(needs, ",")
	vals := make([]any, len(keys))
	data := map[string]any{}
	for row.Next() {
		row.Scan(vals...)
	}
	for i := range keys {
		data[keys[i]] = vals[i]
	}
	return data, nil
}
