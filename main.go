package main

import (
	"fmt"
	"net/http"
	"os"
)

func handler(w http.ResponseWriter, r *http.Request) {
	db := os.Getenv("DB_NAME")
	fmt.Fprintf(w, "Welcome to Devops Project\nDatabase: %s", db)
}

func main() {
	http.HandleFunc("/", handler)
	http.ListenAndServe(":8080", nil)
}
