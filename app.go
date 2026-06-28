package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

type App struct {
	Mux *mux.Router
	Db  *sql.DB
}

func (a *App) initialize(DB_USER, DB_PASSWORD, DB_NAME string) error {
	connectionString := fmt.Sprintf("%v:%v@tcp(localhost:3306)/%v", DB_USER, DB_PASSWORD, DB_NAME)
	var err error
	a.Db, err = sql.Open("mysql", connectionString)
	if err != nil {
		return err
	}
	a.Mux = mux.NewRouter().StrictSlash(true)
	a.handleRoutes()
	return nil
}
func (a *App) start(address string) {
	log.Fatal(http.ListenAndServe(address, a.Mux))
}
func sendRequests(w http.ResponseWriter, statuscode int, payload interface{}) {
	data, _ := json.Marshal(payload)
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(statuscode)
	w.Write(data)
}
func sendError(w http.ResponseWriter, statuscode int, err string) {
	err_message := map[string]string{"error": err}
	sendRequests(w, statuscode, err_message)
}
func (a *App) GetProducts(w http.ResponseWriter, r *http.Request) {
	prducts, err := getProducts(a.Db)
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	sendRequests(w, http.StatusOK, prducts)
}
func (a *App) GetProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key, err := strconv.Atoi(vars["id"])
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	p := Model{Id: key}
	err = p.getProduct(a.Db)
	if err != nil {
		switch err {
		case sql.ErrNoRows:
			sendError(w, http.StatusNotFound, err.Error())
			return
		default:
			sendError(w, http.StatusInternalServerError, err.Error())
			return
		}

	}
	sendRequests(w, http.StatusOK, p)
}
func (a *App) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var m Model
	err := json.NewDecoder(r.Body).Decode(&m)
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	err = m.createProduct(a.Db)
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	sendRequests(w, http.StatusOK, m)
}
func (a *App) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key, err := strconv.Atoi(vars["id"])
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var m Model
	err = json.NewDecoder(r.Body).Decode(&m)
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	m.Id = key
	err = m.updateProduct(a.Db)
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	sendRequests(w, http.StatusOK, m)
}
func (a *App) deleteProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key, err := strconv.Atoi(vars["id"])
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	m := Model{Id: key}

	err = m.deleteProduct(a.Db)
	if err != nil {
		sendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	sendRequests(w, http.StatusOK, m)
}

func (a *App) handleRoutes() {
	a.Mux.HandleFunc("/products", a.GetProducts).Methods("GET")
	a.Mux.HandleFunc("/product/{id}", a.GetProduct).Methods("GET")
	a.Mux.HandleFunc("/product", a.CreateProduct).Methods("POST")
	a.Mux.HandleFunc("/product/{id}", a.UpdateProduct).Methods("PUT")
	a.Mux.HandleFunc("/product/{id}", a.deleteProduct).Methods("DELETE")

}
