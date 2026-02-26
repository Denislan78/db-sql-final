package main

import (
	"database/sql"
	"errors"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

// ------------------------------------------------------------
// Add — регистрация посылки
// ------------------------------------------------------------

func (s ParcelStore) Add(p Parcel) (int, error) {
	res, err := s.db.Exec(`
		INSERT INTO parcel (client, status, address, created_at)
		VALUES (?, ?, ?, ?)
	`, p.Client, p.Status, p.Address, p.CreatedAt)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

// ------------------------------------------------------------
// Get — получение посылки по номеру
// ------------------------------------------------------------

func (s ParcelStore) Get(number int) (Parcel, error) {
	row := s.db.QueryRow(`
		SELECT number, client, status, address, created_at
		FROM parcel
		WHERE number = ?
	`, number)

	var p Parcel

	err := row.Scan(
		&p.Number,
		&p.Client,
		&p.Status,
		&p.Address,
		&p.CreatedAt,
	)
	if err != nil {
		return Parcel{}, err
	}

	return p, nil
}

// ------------------------------------------------------------
// GetByClient — получение списка посылок клиента
// ------------------------------------------------------------

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	rows, err := s.db.Query(`
		SELECT number, client, status, address, created_at
		FROM parcel
		WHERE client = ?
	`, client)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Parcel

	for rows.Next() {
		var p Parcel
		err := rows.Scan(
			&p.Number,
			&p.Client,
			&p.Status,
			&p.Address,
			&p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		result = append(result, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

// ------------------------------------------------------------
// SetStatus — изменение статуса посылки
// ------------------------------------------------------------

func (s ParcelStore) SetStatus(number int, status string) error {
	_, err := s.db.Exec(`
		UPDATE parcel
		SET status = ?
		WHERE number = ?
	`, status, number)

	return err
}

// ------------------------------------------------------------
// SetAddress — изменение адреса
// Можно менять ТОЛЬКО если статус registered
// ------------------------------------------------------------

func (s ParcelStore) SetAddress(number int, address string) error {
	res, err := s.db.Exec(`
		UPDATE parcel
		SET address = ?
		WHERE number = ? AND status = ?
	`, address, number, ParcelStatusRegistered)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("address can be changed only for registered parcels")
	}

	return nil
}

// ------------------------------------------------------------
// Delete — удаление посылки
// Можно удалять ТОЛЬКО если статус registered
// ------------------------------------------------------------

func (s ParcelStore) Delete(number int) error {
	res, err := s.db.Exec(`
		DELETE FROM parcel
		WHERE number = ? AND status = ?
	`, number, ParcelStatusRegistered)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("only registered parcels can be deleted")
	}

	return nil
}
