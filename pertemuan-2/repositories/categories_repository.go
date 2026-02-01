package repositories

import (
	"database/sql"
	models "pertemuan-2/model"
)

type CategoriesRepository struct {
	db *sql.DB
}

func NewCategoriesRepository(db *sql.DB) *CategoriesRepository {
	return &CategoriesRepository{db: db}
}

func (repo *CategoriesRepository) GetAllCategories() ([]models.Categories, error) {
	query := "SELECT id, name, description, created_at FROM categories"
	rows, err := repo.db.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	categories := make([]models.Categories, 0)
	for rows.Next() {
		var category models.Categories
		err := rows.Scan(&category.ID, &category.Name, &category.Description, &category.CreatedAt)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, nil
}

func (repo *CategoriesRepository) Create(category *models.Categories) error {
	query := "INSERT INTO categories (name, description) VALUES ($1, $2) RETURNING id"
	err := repo.db.QueryRow(query, category.Name, category.Description).Scan(&category.ID)
	return err
}
