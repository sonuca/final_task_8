package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	// реализуйте добавление строки в таблицу parcel, используйте данные из переменной p
	row, err := s.db.Exec("INSERT INTO parcel (client, status, address, created_at) VALUES (?, ?, ?, ?)",
		p.Client, p.Status, p.Address, p.CreatedAt)
	if err != nil {
		return 0, err
	}

	// Получаем ID последней вставленной строки
	lastInsertID, err := row.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(lastInsertID), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	row := s.db.QueryRow("SELECT number, client, status, address, created_at FROM parcel WHERE number = :number",
		sql.Named("number", number))
	// заполните объект Parcel данными из таблицы
	p := Parcel{}
	// Скан результата в структуру Parcel
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		// ошибка "нет строки с таким номером"
		if err == sql.ErrNoRows {
			return p, fmt.Errorf("sql: no rows in result set: %w", err)
		}
		fmt.Println(err)
		return p, err
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	row, err := s.db.Query("SELECT number, client, status, address, created_at FROM parcel WHERE client = :client",
		sql.Named("client", client))
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	defer row.Close()

	// заполните срез Parcel данными из таблицы
	var res []Parcel

	for row.Next() {
		var p Parcel
		err = row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			fmt.Println(err)
			return nil, err
		}
		res = append(res, p)
	}

	// Проверяем, были ли ошибки при обходе строк
	if err := row.Err(); err != nil {
		fmt.Println(err)
		return nil, err
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	_, err := s.db.Exec("UPDATE parcel SET status = :status WHERE number = :number",
		sql.Named("number", number),
		sql.Named("status", status))
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// менять адрес можно только если значение статуса registered
	row := s.db.QueryRow("SELECT status FROM parcel WHERE number = :number",
		sql.Named("number", number))
	var status string
	if err := row.Scan(&status); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("Number %d not found", number)
		}
		fmt.Println(err)
		return err
	}

	if status != "registered" {
		return fmt.Errorf("Current status: %s", status)
	}

	// реализуйте обновление адреса в таблице parcel
	_, err := s.db.Exec("UPDATE parcel SET address = :address WHERE number = :number",
		sql.Named("number", number),
		sql.Named("address", address))
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

func (s ParcelStore) Delete(number int) error {
	// удалять строку можно только если значение статуса registered
	row := s.db.QueryRow("SELECT status FROM parcel WHERE number = :number",
		sql.Named("number", number))
	var status string
	if err := row.Scan(&status); err != nil {
		fmt.Println(err)
		return err
	}

	if status != "registered" {
		return fmt.Errorf("Current status: %s", status)
	}

	// реализуйте удаление строки из таблицы parcel
	_, err := s.db.Exec("DELETE FROM parcel WHERE number = :number",
		sql.Named("number", number))
	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}
