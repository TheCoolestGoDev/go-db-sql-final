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
	res, err := s.db.Exec("insert into parcel (Client, Status, Address, Created_at) values (?,?,?,?)",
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
	db, err := sql.Open("sqlite", "tracker.db")
	if err != nil {
		fmt.Println(err)
		return Parcel{}, err
	}
	defer db.Close()
	// заполните объект Parcel данными из таблицы
	row := db.QueryRow("select Number, Client, Status, Address, Created_at from parcel where Number = ?", number)
	p := Parcel{}
	err = row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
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
	row, err := s.db.Query("select Number,Client,Status,Address,Created_at from parcel where Client = ?", client)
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
			return []Parcel{}, err
		}
		res = append(res, p)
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
	_, err = db.Exec("update parcel set status = ? where Number= ?", status, number)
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
	row := db.QueryRow("select Status from parcel where Number = ?", number)
	var orderStatus string
	err = row.Scan(&orderStatus)
	if err != nil {
		fmt.Println(err)
		return err
	}
	if orderStatus != ParcelStatusRegistered {
		return fmt.Errorf("нельзя изменить адрес, статус посылки %s", orderStatus)
	}
	_, err = db.Exec("update parcel set Address = ? where number = ?", address, number)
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
	row := db.QueryRow("select Status from parcel where Number = ?", number)
	var orderStatus string
	err = row.Scan(&orderStatus)
	if err != nil {
		fmt.Println(err)
		return err
	}
	if orderStatus != ParcelStatusRegistered {
		return fmt.Errorf("нельзя изменить адрес, статус посылки %s", orderStatus)
	}
	_, err = db.Exec("delete from parcel where Number = ?", number)
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}
