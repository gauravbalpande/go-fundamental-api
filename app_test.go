package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
)

var a App

func TestMain(m *testing.M) {
	err := a.initialize(DB_USER, DB_PASSWORD, "test")
	if err != nil {
		log.Fatal(err)
	}
	createTable()
	m.Run()
}
func createTable() {
	query := `create table if not exists products(
	         id int not null auto_increment,
			 name varchar(50) not null,
			 quantity int,
			 price float(10,7),
			 primary key(id)
			 	         );`
	_, err := a.Db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}
func clearTable() {
	a.Db.Exec("DELETE FROM products")
	a.Db.Exec("ALTER TABLE products AUTO_INCREMENT = 1")
}
func addProduct(name string, quantity int, price float64) {
	query := `Insert into products (name,quantity,price) values (?,?,?)`
	a.Db.Exec(query, name, quantity, price)
}
func TestGet(t *testing.T) {
	clearTable()
	addProduct("mouse", 50, 100.00)
	req, _ := http.NewRequest("GET", "/product/1", nil)
	res := sendRequest(req)
	checkstatusCode(t, http.StatusOK, res.Code)
}
func checkstatusCode(t *testing.T, expect, actual int) {
	if expect != actual {
		t.Errorf("expected %v and actual %v ", expect, actual)
	}
}
func sendRequest(request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	a.Mux.ServeHTTP(recorder, request)
	return recorder
}
func TestCreate(t *testing.T) {
	clearTable()
	product := []byte(`{"name":"chair","quantity":70,"price":100.00}`)
	req, err := http.NewRequest("POST", "/product", bytes.NewBuffer(product))
	log.Println(err)
	res := sendRequest(req)
	checkstatusCode(t, http.StatusOK, res.Code)

	var checkMap map[string]interface{}
	json.Unmarshal(res.Body.Bytes(), &checkMap)
	if checkMap["name"] != "chair" {
		t.Errorf("error as expected is chair but got %v", checkMap["name"])
	}
	if checkMap["price"] != 100.00 {
		t.Errorf("error as expected is 100.00 but got %v", checkMap["price"])
	}

}
func TestDelete(t *testing.T) {
	clearTable()
	addProduct("charger", 60, 50.00)

	req, _ := http.NewRequest("GET", "/product/1", nil)
	res := sendRequest(req)
	checkstatusCode(t, http.StatusOK, res.Code)

	req, _ = http.NewRequest("DELETE", "/product/1", nil)
	res = sendRequest(req)
	checkstatusCode(t, http.StatusOK, res.Code)

	req, _ = http.NewRequest("GET", "/product/1", nil)
	res = sendRequest(req)
	checkstatusCode(t, http.StatusNotFound, res.Code)
}

func TestUpdate(t *testing.T) {
	clearTable()
	addProduct("charger", 60, 50.00)

	req, _ := http.NewRequest("GET", "/product/1", nil)
	res := sendRequest(req)
	var old map[string]interface{}
	json.Unmarshal(res.Body.Bytes(), &old)

	product := []byte(`{"name":"charger","quantity":70,"price":100.00}`)
	req, err := http.NewRequest("PUT", "/product/1", bytes.NewBuffer(product))
	log.Println(err)
	res = sendRequest(req)
	var new map[string]interface{}
	json.Unmarshal(res.Body.Bytes(), &new)

	if old["price"] != new["price"] {
		t.Errorf("error as expected:%v and got %v", old["id"], new["id"])
	}

}
