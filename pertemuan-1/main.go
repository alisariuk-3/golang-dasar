package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Categories struct {
	ID          int64  `json:"id"`
	Nama        string `json:"nama"`
	Description string `json:"description"`
}

var categories = []Categories{
	{
		ID:          time.Now().UnixMilli(),
		Nama:        "Daging",
		Description: "Daging kaya akan protein",
	},
}

// Helper Functions

func getIDFromURL(r *http.Request) (int, error) {
	idStr := strings.TrimPrefix(r.URL.Path, "/categories/")
	return strconv.Atoi(idStr)
}

func findCategoryByID(id int64) (*Categories, int) {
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

// Handler Functions

func createCategories(w http.ResponseWriter, r *http.Request) {
	var newCategories Categories

	err := json.NewDecoder(r.Body).Decode(&newCategories)
	if err != nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}

	newCategories.ID = time.Now().UnixMilli()
	categories = append(categories, newCategories)

	generateResponse(w, http.StatusCreated, newCategories)
}

func getCategoriesById(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromURL(r)
	if err != nil {
		http.Error(w, "Invalid Categories ID", http.StatusBadRequest)
		return
	}

	category, _ := findCategoryByID(int64(id))
	if category != nil {
		generateResponse(w, http.StatusOK, category)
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

	category, index := findCategoryByID(int64(id))
	if category == nil {
		http.Error(w, "Categories Not Found", http.StatusNotFound)
		return
	}

	updatedCategories.ID = int64(id)
	categories[index] = updatedCategories

	generateResponse(w, http.StatusOK, updatedCategories)
}

func deleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := getIDFromURL(r)
	if err != nil {
		http.Error(w, "Invalid Categories ID", http.StatusBadRequest)
		return
	}

	category, index := findCategoryByID(int64(id))
	if category == nil {
		http.Error(w, "Categories Not Found", http.StatusNotFound)
		return
	}

	categories = append(categories[:index], categories[index+1:]...)

	generateResponse(w, http.StatusOK, map[string]string{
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
			generateResponse(w, http.StatusOK, categories)
		} else if r.Method == "POST" {
			createCategories(w, r)
		}
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		generateResponse(w, http.StatusOK, map[string]string{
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
