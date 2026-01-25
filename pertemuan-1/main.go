package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Produk struct {
	ID          int    `json:"id"`
	Nama        string `json:"nama"`
	Description int    `json:"description"`
}

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "OK",
			"message": "API is healty",
		})
	})

	fmt.Println("Server run on PORT 8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Failed run server")
	}
}
