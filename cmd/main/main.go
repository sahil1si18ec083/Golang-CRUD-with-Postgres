package main

import (
	"fmt"
	"net/http"

	"github.com/akhil/go-bookstore/pkg/routes"
	"github.com/gorilla/mux"
)

func main() {
	fmt.Println("go server running")
	r := mux.NewRouter()
	routes.RegisterBookStoreRoutes(r)

	http.ListenAndServe(":9010", r)

}
