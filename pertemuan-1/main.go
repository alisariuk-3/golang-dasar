package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Categories struct {
	ID          int    `json:"id"`
	Nama        string `json:"nama"`
	Description string `json:"description"`
}

var categories = []Categories{
	{
		ID:          1,
		Nama:        "Daging",
		Description: "Daging kaya akan protein",
	},
}

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "OK",
			"message": "API is healty",
		})
	})

	http.HandleFunc("/categories", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(categories)
		}
	})

	fmt.Println("Server run on PORT 8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Failed run server")
	}
}
