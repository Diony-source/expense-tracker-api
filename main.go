package main

import (
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", pingHandler)
	mux.HandleFunc("GET /expenses", getExpensesHandler)
	mux.HandleFunc("POST /expenses", createExpenseHandler)
	mux.HandleFunc("DELETE /expenses/{id}", deleteExpenseHandler)
	mux.HandleFunc("GET /expenses/summary", summaryHandler)

	fmt.Println("Expenses Tracker API running on :8080...")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Println("listen and serve error!", err)
	}
}
