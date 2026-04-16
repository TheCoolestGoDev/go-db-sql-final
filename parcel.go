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
	res, err := s.db.Exec("INSERT into parcel (Client, Status, Address, Created_at) values (?,?,?,?)",
		p.Client, p.Status, p.Address, p.CreatedAt)
	if err != nil {
		fmt.Println(err)
		return 0, err
	}
	// верните идентификатор последней добавленной записи
	id, err := res.LastInsertId()
	if err != nil {
		fmt.Println(err)
		return 0, err
	}
	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка

	defer s.db.Close()
	// заполните объект Parcel данными из таблицы
	row := s.db.QueryRow("SELECT Number, Client, Status, Address, Created_at from parcel WHERE Number = ?", number)
	p := Parcel{}
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		fmt.Println(err)
		return Parcel{}, err
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк
	// заполните срез Parcel данными из таблицы
	row, err := s.db.Query("SELECT Number,Client,Status,Address,Created_at FROM parcel WHERE Client = ?", client)
	if err != nil {
		fmt.Println(err)
		return []Parcel{}, err
	}
	defer row.Close()
	var res []Parcel
	for row.Next() {
		p := Parcel{}
		err = row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			fmt.Println(err)
			return nil, err
		}
		res = append(res, p)
	}
	if err = row.Err(); err != nil {
		fmt.Println(err)
		return nil, err
	}
	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		fmt.Println(err)
		return err
	}
	defer db.Close()
	_, err = db.Exec("UPDATE parcel set status = ? WHERE Number= ?", status, number)
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		fmt.Println(err)
		return err
	}
	defer db.Close()
	row := db.QueryRow("SELECT Status from parcel WHERE Number = ?", number)
	var orderStatus string
	err = row.Scan(&orderStatus)
	if err != nil {
		fmt.Println(err)
		return err
	}
	if orderStatus != ParcelStatusRegistered {
		return fmt.Errorf("нельзя изменить адрес, статус посылки %s", orderStatus)
	}
	_, err = db.Exec("UPDATE parcel set Address = ? WHERE Number = ?", address, number)
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		fmt.Println(err)
		return err
	}
	defer db.Close()
	row := db.QueryRow("SELECT Status from parcel WHERE Number = ?", number)
	var orderStatus string
	err = row.Scan(&orderStatus)
	if err != nil {
		fmt.Println(err)
		return err
	}
	if orderStatus != ParcelStatusRegistered {
		return fmt.Errorf("нельзя изменить адрес, статус посылки %s", orderStatus)
	}
	_, err = db.Exec("DELETE from parcel WHERE Number = ?", number)
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}
