package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/akhil/go-bookstore/pkg/models"
)

func CreateBook(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var b models.Book
	err := json.NewDecoder(r.Body).Decode(&b)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	fmt.Println(b)
	b.CreateBook()
	err = json.NewEncoder(w).Encode(b)
	if err != nil {
		http.Error(w, "Error encoding JSON", http.StatusInternalServerError)
		return
	}

}
func GetBook(w http.ResponseWriter, r *http.Request) {

}
func GetBookById(w http.ResponseWriter, r *http.Request) {

}
func UpdateBook(w http.ResponseWriter, r *http.Request) {

}
func DeleteBook(w http.ResponseWriter, r *http.Request) {

}
