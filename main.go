package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
)

const filename = "expenses.json"

type Expense struct {
	Amount   float64
	Category string
}

func load() ([]Expense, error) {
	raw, err := os.ReadFile(filename)
	if errors.Is(err, os.ErrNotExist) {
		return []Expense{}, nil
	}
	if err != nil {
		return nil, err
	}
	list := []Expense{}
	err = json.Unmarshal(raw, &list)
	if err != nil {
		return nil, err
	}
	return list, nil
}

func save(list []Expense) error {
	data, err := json.MarshalIndent(list, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func xxxHandler(w http.ResponseWriter, r *http.Request) {
	list, err := load()
	if err != nil {
		http.Error(w, "failed to load", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func main() {
	http.HandleFunc("/xxx", xxxHandler)

	fmt.Println("listening on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("server error:", err)
	}
}
