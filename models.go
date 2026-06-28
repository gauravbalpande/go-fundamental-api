package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
)

type Model struct {
	Id       int     `json:"id"`
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

func getProducts(db *sql.DB) ([]Model, error) {
	rows, err := db.Query("select * from products")
	if err != nil {
		log.Fatal(err)
	}
	products := []Model{}
	for rows.Next() {
		var product Model
		err := rows.Scan(&product.Id, &product.Name, &product.Quantity, &product.Price)
		if err != nil {
			log.Fatal(err)
		}
		products = append(products, product)
	}
	return products, nil
}

func (m *Model) getProduct(db *sql.DB) error {
	query := fmt.Sprintf("select * from products where id=?")
	row := db.QueryRow(query, m.Id)

	err := row.Scan(&m.Id, &m.Name, &m.Quantity, &m.Price)
	if err != nil {
		return err
	}
	return nil
}
func (m *Model) createProduct(db *sql.DB) error {
	// query := fmt.Sprintf("insert into products (Name,Quantity,Price) values(%v,%v,%v)", m.Name, m.Quantity, m.Price)
	query := `INSERT INTO products (Id,Name, Quantity, Price)
              VALUES (?,?, ?, ?)`
	res, err := db.Exec(query, m.Id, m.Name, m.Quantity, m.Price)
	if err != nil {
		return err
	}
	lastId, err := res.LastInsertId()
	if err != nil {
		return err
	}
	m.Id = int(lastId)
	return nil

}
func (m *Model) updateProduct(db *sql.DB) error {
	query := `Update products set Name=?, Quantity=?, Price=? where Id=?`
	res, err := db.Exec(query, m.Name, m.Quantity, m.Price, m.Id)
	if err != nil {
		return err
	}
	rowAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowAffected == 0 {
		return errors.New("No row affected")
	}

	return err

}
func (m *Model) deleteProduct(db *sql.DB) error {
	query := `delete from products where id=?`
	_, err := db.Exec(query, m.Id)
	if err != nil {
		return err
	}

	return err

}
