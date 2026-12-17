package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		fmt.Println("failed to encode json", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	resp := make(map[string]string)
	resp["error"] = message
	writeJSON(w, status, resp)
}

func pingHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Pong!")
}

func getExpensesHandler(w http.ResponseWriter, r *http.Request) {
	expenses, err := loadExpenses("expenses.json")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load expenses")
		return
	}
	writeJSON(w, http.StatusOK, expenses)
}

func createExpenseHandler(w http.ResponseWriter, r *http.Request) {
	var newExpense Expense
	err := json.NewDecoder(r.Body).Decode(&newExpense)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	newExpense.Category = strings.ToLower(newExpense.Category)
	newExpense.Category = strings.TrimSpace(newExpense.Category)
	newExpense.Description = strings.TrimSpace(newExpense.Description)

	if newExpense.Description == "" || newExpense.Category == "" || newExpense.Amount <= 0 {
		writeError(w, http.StatusBadRequest, "invalid expense data")
		return
	}

	expenses, err := loadExpenses("expenses.json")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load expenses")
		return
	}

	maxID := 0
	for id := range expenses {
		if id > maxID {
			maxID = id
		}
	}
	newExpense.ID = maxID + 1
	expenses[newExpense.ID] = &newExpense

	err = saveExpenses("expenses.json", expenses)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save expenses")
		return
	}

	writeJSON(w, http.StatusCreated, newExpense)
}
