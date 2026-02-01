package repositories

import (
	"database/sql"
	"errors"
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

func (repo *CategoriesRepository) GetByID(id int) (*models.Categories, error) {
	query := "SELECT id, name, description, created_at FROM categories WHERE id = $1"

	var c models.Categories
	err := repo.db.QueryRow(query, id).Scan(&c.ID, &c.Name, &c.Description, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, errors.New("Category not found")
	}
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (repo *CategoriesRepository) Update(category *models.Categories) error {
	query := "UPDATE categories SET name = $1, description = $2 WHERE id = $3"
	result, err := repo.db.Exec(query, category.Name, category.Description, category.ID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("Category not found")
	}

	return nil
}

func (repo *CategoriesRepository) Delete(id int) error {
	query := "DELETE FROM categories WHERE id = $1"
	result, err := repo.db.Exec(query, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("Category not found")
	}

	return err
}
