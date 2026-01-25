package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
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

func getIDFromURL(r *http.Request) (int, error) {
	idStr := strings.TrimPrefix(r.URL.Path, "/categories/")
	return strconv.Atoi(idStr)
}

func findCategoryByID(id int) (*Categories, int) {
	for i, c := range categories {
		if c.ID == id {
			return &categories[i], i
		}
	}
	return nil, -1
}

func generateResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func createCategories(w http.ResponseWriter, r *http.Request) {
	var newCategories Categories

	err := json.NewDecoder(r.Body).Decode(&newCategories)
	if err != nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	newCategories.ID = len(categories) + 1
	categories = append(categories, newCategories)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newCategories)
}

func getCategoriesById(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromURL(r)
	if err != nil {
		http.Error(w, "Invalid Categories ID", http.StatusBadRequest)
		return
	}

	category, _ := findCategoryByID(id)
	if category != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(category)
		return
	}

	http.Error(w, "Categories Not Found", http.StatusNotFound)
}

func updateCategory(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromURL(r)
	if err != nil {
		http.Error(w, "Invalid Categories ID", http.StatusBadRequest)
		return
	}

	var updatedCategories Categories
	err = json.NewDecoder(r.Body).Decode(&updatedCategories)
	if err != nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	category, index := findCategoryByID(id)
	if category == nil {
		http.Error(w, "Categories Not Found", http.StatusNotFound)
		return
	}

	updatedCategories.ID = id
	categories[index] = updatedCategories

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedCategories)
}

func deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromURL(r)
	if err != nil {
		http.Error(w, "Invalid Categories ID", http.StatusBadRequest)
		return
	}

	category, index := findCategoryByID(id)
	if category == nil {
		http.Error(w, "Categories Not Found", http.StatusNotFound)
		return
	}

	categories = append(categories[:index], categories[index+1:]...)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Categories Deleted Successfully",
	})
}

func main() {
	http.HandleFunc("/categories/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			getCategoriesById(w, r)
		} else if r.Method == "PUT" {
			updateCategory(w, r)
		} else if r.Method == "DELETE" {
			deleteCategory(w, r)
		}
	})

	http.HandleFunc("/categories", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(categories)
		} else if r.Method == "POST" {
			createCategories(w, r)
		}
	})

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
