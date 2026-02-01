package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	database "pertemuan-2/databases"
	handlers "pertemuan-2/handlers"
	"pertemuan-2/repositories"
	"pertemuan-2/services"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Port   string `mapstructure:"PORT"`
	DBConn string `mapstructure:"DB_CONN"`
}

func main() {
	var err error

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if _, err := os.Stat(".env"); err == nil {
		viper.SetConfigFile(".env")
		_ = viper.ReadInConfig()
	}

	config := Config{
		Port:   viper.GetString("PORT"),
		DBConn: viper.GetString("DB_CONN"),
	}

	db, err := database.InitDB(config.DBConn)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()

	repositories := repositories.NewCategoriesRepository(db)
	services := services.NewCategoriesService(repositories)
	handlers := handlers.NewCategoriesHandler(services)

	// HTTP Routes
	http.HandleFunc("/categories", handlers.HandleCategories)
	http.HandleFunc("/categories/", handlers.HandleCategoryByID)
	http.HandleFunc("/health", handlers.HealthCheck)

	addr := "0.0.0.0:" + config.Port
	fmt.Println("Server running in", addr)

	err = http.ListenAndServe(addr, nil)
	if err != nil {
		fmt.Println("Failed to start server:", err)
	}

	println(config.Port)
}
