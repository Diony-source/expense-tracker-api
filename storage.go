package main

import (
	"encoding/json"
	"errors"
	"os"
)

func loadExpenses(filename string) (map[int]*Expense, error) {
	rawData, err := os.ReadFile(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return make(map[int]*Expense), nil
		}
		return nil, err
	}
	var expenses map[int]*Expense
	err = json.Unmarshal(rawData, &expenses)
	if err != nil {
		return nil, err
	}
	return expenses, nil
}

func saveExpenses(filename string, expenses map[int]*Expense) error {
	data, err := json.MarshalIndent(expenses, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return err
	}
	return nil
}
