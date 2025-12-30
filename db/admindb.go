package db

import (
	"baas/global"
	"baas/structs"
	"fmt"
)

func AddClient(input structs.Client) bool {
	q := fmt.Sprintf("insert into client (name, business, address, plan, start, end, pages, db, phone, domain) values ('%s', '%s', '%s', %d, %d, %d, %d, '%s', '%s', '%s')",
		input.Name, input.Business, input.Address, input.Plan, input.Start, input.End, input.Pages, input.DB, input.Phone, input.Domain)
	_, err := global.MyDb.Exec(q)
	if err != nil {
		fmt.Println("Error inserting client:", err)
		return false
	}
	return true
}

func ClientList() ([]structs.Client, error) {
	var clients []structs.Client
	row, err := global.MyDb.Query("select id,name, business, address, plan, start, end, pages, db, phone, domain from client;")
	if err != nil {
		fmt.Println("Error fetching clients:", err)
		return nil, err
	}
	defer row.Close()

	for row.Next() {
		temp := structs.Client{}
		row.Scan(&temp.ID, &temp.Name, &temp.Business, &temp.Address, &temp.Plan, &temp.Start, &temp.End, &temp.Pages, &temp.DB, &temp.Phone, &temp.Domain)
		clients = append(clients, temp)
	}
	return clients, nil
}

func Client(id int) (structs.Client, error) {
	var client = structs.Client{}
	row := global.MyDb.QueryRow("select id,name, business, address, plan, start, end, pages, db, phone, domain from client where id=?", id)
	if err := row.Err(); err != nil {
		return structs.Client{}, err
	}
	row.Scan(&client.ID, &client.Name, &client.Business, &client.Address, &client.Plan, &client.Start, &client.End, &client.Pages, &client.DB, &client.Phone, &client.Domain)

	return client, nil
}

func Update(id int, key string, data any) bool {
	q := fmt.Sprintf("update client set %s=%v where id=%d", key, data, id)
	_, err := global.MyDb.Exec(q)
	if err != nil {
		fmt.Println("Error updating client:", err)
		return false
	}
	return true
}

func Delete(id int) bool {
	q := fmt.Sprintf("delete from client where id=%d", id)
	_, err := global.MyDb.Exec(q)
	if err != nil {
		fmt.Println("Error deleting client:", err)
		return false
	}
	return true
}
