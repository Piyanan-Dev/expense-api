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

func expenseHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		list, err := load()
		if err != nil {
			http.Error(w, "fail to load", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	case http.MethodPost:
		var e Expense
		err := json.NewDecoder(r.Body).Decode(&e)
		if err != nil {
			http.Error(w, "Decode err:", http.StatusBadRequest)
			return
		}
		if e.Amount <= 0 {
			http.Error(w, "Amounr<0:", http.StatusBadRequest)
			return
		}
		list, err := load()
		if err != nil {
			http.Error(w, "Load err:", http.StatusInternalServerError)
			return
		}
		list = append(list, e)
		err = save(list)
		if err != nil {
			http.Error(w, "Save err:", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(e)
	}
}

func main() {
	http.HandleFunc("/expense", expenseHandler)
	fmt.Println("listen on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("server Error:", err)
	}
}
